//! Samples systemd services and builds `services` snapshots. See
//! docs/PROTOCOL.md#services.

use std::collections::HashMap;
use std::sync::Arc;
use std::time::{Duration, Instant};

use tokio::sync::mpsc;
use tokio::time::{MissedTickBehavior, interval};
use tracing::{debug, warn};

use crate::protocol::{MSG_SERVICES, Msg, ServiceInfo, ServiceList};
use crate::systemd::{Details, Systemd, Unit};

/// How often a full snapshot is sent.
const SNAPSHOT_INTERVAL: Duration = Duration::from_secs(30);
/// How often units are listed to catch a state change early.
const CHECK_INTERVAL: Duration = Duration::from_secs(5);

/// Sends a `services` snapshot right away, every 30 seconds, and as soon as
/// a unit changes state or a unit appears or goes away. Runs until `out` is
/// closed.
pub async fn sample_loop(sd: Arc<Systemd>, out: mpsc::Sender<Msg>) {
    let mut snapshots = Snapshots::default();
    let mut last: Option<Vec<(String, String)>> = None;
    let mut snapshot = interval(SNAPSHOT_INTERVAL);
    snapshot.set_missed_tick_behavior(MissedTickBehavior::Skip);
    let mut check = interval(CHECK_INTERVAL);
    check.set_missed_tick_behavior(MissedTickBehavior::Skip);
    loop {
        let units = tokio::select! {
            _ = snapshot.tick() => match sd.list_services().await {
                Ok(units) => units,
                Err(e) => {
                    warn!("can't list services: {e:#}");
                    continue;
                }
            },
            _ = check.tick() => match sd.list_services().await {
                Ok(units) if last.as_ref() != Some(&states(&units)) => {
                    snapshot.reset();
                    units
                }
                Ok(_) => continue,
                Err(e) => {
                    debug!("can't list services: {e:#}");
                    continue;
                }
            },
        };
        last = Some(states(&units));
        let mut with_details = Vec::with_capacity(units.len());
        for unit in units {
            let details = sd.details(&unit).await;
            with_details.push((unit, details));
        }
        let list = snapshots.build(with_details, Instant::now());
        let msg = match Msg::new(MSG_SERVICES).with_data(&list) {
            Ok(msg) => msg,
            Err(e) => {
                warn!("can't encode services: {e:#}");
                continue;
            }
        };
        if out.send(msg).await.is_err() {
            return;
        }
    }
}

/// Builds snapshots, remembering each unit's CPU time for the next one.
#[derive(Default)]
pub struct Snapshots {
    cpu_nsec: HashMap<String, u64>,
    at: Option<Instant>,
}

impl Snapshots {
    pub fn build(&mut self, units: Vec<(Unit, Details)>, now: Instant) -> ServiceList {
        let elapsed = self
            .at
            .map(|at| now.saturating_duration_since(at).as_nanos());
        let mut cpu_nsec = HashMap::new();
        let units = units
            .into_iter()
            .map(|(u, d)| {
                let running = !matches!(u.active_state.as_str(), "inactive" | "failed");
                let before = self.cpu_nsec.get(&u.name).copied();
                let cpu_percent = match (running, elapsed, before, d.cpu_nsec) {
                    (true, Some(e), Some(before), Some(now)) => cpu_percent(before, now, e),
                    _ => None,
                };
                if let Some(n) = d.cpu_nsec {
                    cpu_nsec.insert(u.name.clone(), n);
                }
                ServiceInfo {
                    name: u.name,
                    description: u.description,
                    load_state: u.load_state,
                    active_state: u.active_state,
                    sub_state: u.sub_state,
                    since: d.since,
                    restarts: d.restarts.unwrap_or(0),
                    memory: d.memory.filter(|_| running),
                    cpu_percent,
                }
            })
            .collect();
        self.cpu_nsec = cpu_nsec;
        self.at = Some(now);
        ServiceList { units }
    }
}

/// Percent of one core, to one decimal. `None` when the counter went back
/// (the unit restarted) or no time passed.
fn cpu_percent(before: u64, now: u64, elapsed_nsec: u128) -> Option<f64> {
    if now < before || elapsed_nsec == 0 {
        return None;
    }
    let p = (now - before) as f64 / elapsed_nsec as f64 * 100.0;
    Some((p * 10.0).round() / 10.0)
}

/// What makes a new snapshot due at once when it changes: which units exist
/// and their `active_state`.
pub fn states(units: &[Unit]) -> Vec<(String, String)> {
    units
        .iter()
        .map(|u| (u.name.clone(), u.active_state.clone()))
        .collect()
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use zbus::zvariant::OwnedObjectPath;

    use super::*;

    fn unit(name: &str, active: &str) -> Unit {
        Unit {
            name: name.into(),
            description: String::new(),
            load_state: "loaded".into(),
            active_state: active.into(),
            sub_state: String::new(),
            path: OwnedObjectPath::try_from("/x").unwrap(),
        }
    }

    fn details(cpu_nsec: u64) -> Details {
        Details {
            since: Some(1_792_915_200),
            restarts: Some(2),
            memory: Some(4096),
            cpu_nsec: Some(cpu_nsec),
        }
    }

    #[test]
    fn cpu_percent_comes_from_the_previous_snapshot() {
        let mut s = Snapshots::default();
        let t0 = Instant::now();
        let first = s.build(vec![(unit("a.service", "active"), details(0))], t0);
        assert_eq!(first.units[0].cpu_percent, None);
        assert_eq!(first.units[0].restarts, 2);
        assert_eq!(first.units[0].memory, Some(4096));

        // 1.5 s of CPU in 10 s is 15% of one core.
        let t1 = t0 + Duration::from_secs(10);
        let next = s.build(
            vec![(unit("a.service", "active"), details(1_500_000_000))],
            t1,
        );
        assert_eq!(next.units[0].cpu_percent, Some(15.0));
    }

    #[test]
    fn stopped_units_have_no_memory_or_cpu() {
        let mut s = Snapshots::default();
        let t0 = Instant::now();
        s.build(vec![(unit("a.service", "active"), details(0))], t0);
        let t1 = t0 + Duration::from_secs(10);
        let list = s.build(vec![(unit("a.service", "failed"), details(5))], t1);
        assert_eq!(list.units[0].cpu_percent, None);
        assert_eq!(list.units[0].memory, None);
        assert_eq!(list.units[0].since, Some(1_792_915_200));
    }

    /// Needs a running systemd: `cargo test services -- --ignored`.
    #[tokio::test]
    #[ignore]
    async fn sends_a_snapshot_at_once() {
        let sd = Arc::new(Systemd::connect().await.unwrap());
        let (tx, mut rx) = mpsc::channel(1);
        let task = tokio::spawn(sample_loop(sd, tx));
        let started = Instant::now();
        let msg = tokio::time::timeout(Duration::from_secs(10), rx.recv())
            .await
            .unwrap()
            .unwrap();
        task.abort();
        let list: serde_json::Value = msg.data.unwrap();
        let units = list["units"].as_array().unwrap();
        assert_eq!(msg.kind, MSG_SERVICES);
        assert!(!units.is_empty());
        eprintln!("{} units in {:?}", units.len(), started.elapsed());
    }

    #[test]
    fn cpu_percent_skips_counter_resets() {
        assert_eq!(cpu_percent(500, 100, 1_000), None);
        assert_eq!(cpu_percent(0, 100, 0), None);
        assert_eq!(cpu_percent(0, 2_000_000_000, 1_000_000_000), Some(200.0));
    }

    #[test]
    fn states_track_names_and_active_state() {
        let a = [unit("a.service", "active"), unit("b.service", "active")];
        let b = [unit("a.service", "active"), unit("b.service", "failed")];
        let c = [unit("a.service", "active")];
        assert_ne!(states(&a), states(&b));
        assert_ne!(states(&a), states(&c));
        assert_eq!(states(&a), states(&a.clone()));
    }

    #[test]
    fn snapshot_json_shape() {
        let mut s = Snapshots::default();
        let list = s.build(
            vec![(unit("a.service", "failed"), Details::default())],
            Instant::now(),
        );
        let json = serde_json::to_value(&list).unwrap();
        assert_eq!(
            json,
            serde_json::json!({ "units": [{
                "name": "a.service", "description": "", "load_state": "loaded",
                "active_state": "failed", "sub_state": "", "since": null,
                "restarts": 0, "memory": null, "cpu_percent": null
            }]})
        );
    }
}
