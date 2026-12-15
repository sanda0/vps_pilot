//! Reads systemd services over D-Bus, for the `services` message. It only
//! lists units and reads properties, never calls a method that changes a
//! unit. See docs/PROTOCOL.md#services.

use anyhow::{Context, Result};
use zbus::proxy::CacheProperties;
use zbus::zvariant::OwnedObjectPath;
use zbus::{Connection, proxy};

#[proxy(
    interface = "org.freedesktop.systemd1.Manager",
    default_service = "org.freedesktop.systemd1",
    default_path = "/org/freedesktop/systemd1"
)]
trait Manager {
    fn list_units(&self) -> zbus::Result<Vec<ListUnitsRow>>;
}

#[proxy(
    interface = "org.freedesktop.systemd1.Unit",
    default_service = "org.freedesktop.systemd1"
)]
trait SdUnit {
    #[zbus(property)]
    fn state_change_timestamp(&self) -> zbus::Result<u64>;
}

#[proxy(
    interface = "org.freedesktop.systemd1.Service",
    default_service = "org.freedesktop.systemd1"
)]
trait SdService {
    #[zbus(property, name = "NRestarts")]
    fn n_restarts(&self) -> zbus::Result<u32>;
    #[zbus(property)]
    fn memory_current(&self) -> zbus::Result<u64>;
    #[zbus(property, name = "CPUUsageNSec")]
    fn cpu_usage_nsec(&self) -> zbus::Result<u64>;
}

/// A connection to systemd on the system bus.
pub struct Systemd {
    conn: Connection,
}

/// A service's details. Each is `None` when systemd doesn't report it, or
/// the unit went away since it was listed.
#[derive(Debug, Default, Clone, PartialEq)]
pub struct Details {
    /// Unix seconds when `active_state` last changed.
    pub since: Option<u64>,
    pub restarts: Option<u32>,
    /// Bytes.
    pub memory: Option<u64>,
    /// CPU time used since the unit started, in nanoseconds.
    pub cpu_nsec: Option<u64>,
}

impl Systemd {
    /// Connects to the system bus and checks that systemd answers.
    pub async fn connect() -> Result<Self> {
        let conn = Connection::system()
            .await
            .context("connect to the system bus")?;
        let sd = Systemd { conn };
        sd.list_services().await?;
        Ok(sd)
    }

    /// The loaded `.service` units, see [`services`].
    pub async fn list_services(&self) -> Result<Vec<Unit>> {
        let manager = ManagerProxy::builder(&self.conn)
            .cache_properties(CacheProperties::No)
            .build()
            .await?;
        let rows = manager.list_units().await.context("systemd ListUnits")?;
        Ok(services(rows))
    }

    /// Reads a unit's details. Never fails: what can't be read is `None`.
    pub async fn details(&self, unit: &Unit) -> Details {
        let (Ok(u), Ok(s)) = (
            self.proxy::<SdUnitProxy>(&unit.path).await,
            self.proxy::<SdServiceProxy>(&unit.path).await,
        ) else {
            return Details::default();
        };
        let (since, restarts, memory, cpu) = tokio::join!(
            u.state_change_timestamp(),
            s.n_restarts(),
            s.memory_current(),
            s.cpu_usage_nsec(),
        );
        Details {
            since: since.ok().and_then(usec_to_secs),
            restarts: restarts.ok(),
            memory: memory.ok().and_then(available),
            cpu_nsec: cpu.ok().and_then(available),
        }
    }

    async fn proxy<'a, P>(&'a self, path: &'a OwnedObjectPath) -> zbus::Result<P>
    where
        P: From<zbus::Proxy<'a>> + zbus::proxy::Defaults,
    {
        zbus::proxy::Builder::<P>::new(&self.conn)
            .path(path)?
            .cache_properties(CacheProperties::No)
            .build()
            .await
    }
}

/// At most this many units are reported.
pub const MAX_UNITS: usize = 1000;

/// Descriptions are cut to this many characters.
const MAX_DESCRIPTION: usize = 256;

/// A service unit as `ListUnits` reports it.
#[derive(Debug, Clone, PartialEq)]
pub struct Unit {
    pub name: String,
    pub description: String,
    pub load_state: String,
    pub active_state: String,
    pub sub_state: String,
    /// The unit's D-Bus object, to read its details.
    pub path: OwnedObjectPath,
}

/// One row of `ListUnits`: name, description, load state, active state,
/// sub state, followed unit, object path, job id, job type, job path.
pub type ListUnitsRow = (
    String,
    String,
    String,
    String,
    String,
    String,
    OwnedObjectPath,
    u32,
    String,
    OwnedObjectPath,
);

/// Keeps the `.service` units of a `ListUnits` reply, sorted by name and
/// capped at [`MAX_UNITS`].
pub fn services(rows: Vec<ListUnitsRow>) -> Vec<Unit> {
    let mut units: Vec<Unit> = rows
        .into_iter()
        .filter(|r| r.0.ends_with(".service"))
        .map(|r| Unit {
            name: r.0,
            description: cut(r.1, MAX_DESCRIPTION),
            load_state: r.2,
            active_state: r.3,
            sub_state: r.4,
            path: r.6,
        })
        .collect();
    units.sort_by(|a, b| a.name.cmp(&b.name));
    units.truncate(MAX_UNITS);
    units
}

/// systemd reports "not available" for counters such as `MemoryCurrent` and
/// `CPUUsageNSec` as the largest 64-bit value.
pub fn available(v: u64) -> Option<u64> {
    (v != u64::MAX).then_some(v)
}

/// A systemd timestamp (microseconds since the epoch, 0 when unset) as Unix
/// seconds.
pub fn usec_to_secs(usec: u64) -> Option<u64> {
    (usec != 0 && usec != u64::MAX).then_some(usec / 1_000_000)
}

fn cut(mut s: String, max: usize) -> String {
    if let Some((i, _)) = s.char_indices().nth(max) {
        s.truncate(i);
    }
    s
}

#[cfg(test)]
mod tests {
    use super::*;

    fn row(name: &str, description: &str) -> ListUnitsRow {
        let path = OwnedObjectPath::try_from("/org/freedesktop/systemd1/unit/x").unwrap();
        (
            name.into(),
            description.into(),
            "loaded".into(),
            "active".into(),
            "running".into(),
            String::new(),
            path.clone(),
            0,
            String::new(),
            path,
        )
    }

    #[test]
    fn services_keeps_service_units_sorted() {
        let units = services(vec![
            row("nginx.service", "web"),
            row("dbus.socket", "socket"),
            row("-.mount", "root"),
            row("cron.service", "cron"),
        ]);
        let names: Vec<&str> = units.iter().map(|u| u.name.as_str()).collect();
        assert_eq!(names, ["cron.service", "nginx.service"]);
        assert_eq!(units[1].description, "web");
        assert_eq!(units[1].active_state, "active");
        assert_eq!(units[1].sub_state, "running");
    }

    #[test]
    fn services_caps_the_list() {
        let rows = (0..MAX_UNITS + 5)
            .map(|i| row(&format!("u{i:04}.service"), ""))
            .collect();
        let units = services(rows);
        assert_eq!(units.len(), MAX_UNITS);
        assert_eq!(units[0].name, "u0000.service");
    }

    #[test]
    fn services_cuts_long_descriptions_on_a_char_boundary() {
        let long = "é".repeat(MAX_DESCRIPTION + 10);
        let units = services(vec![row("a.service", &long)]);
        assert_eq!(units[0].description.chars().count(), MAX_DESCRIPTION);
    }

    #[test]
    fn available_maps_max_to_none() {
        assert_eq!(available(u64::MAX), None);
        assert_eq!(available(0), Some(0));
        assert_eq!(available(12_582_912), Some(12_582_912));
    }

    /// Needs a running systemd: `cargo test systemd -- --ignored`.
    #[tokio::test]
    #[ignore]
    async fn reads_this_machines_services() {
        let sd = Systemd::connect().await.unwrap();
        let units = sd.list_services().await.unwrap();
        let running = units
            .iter()
            .find(|u| u.sub_state == "running")
            .expect("a running service");
        let d = sd.details(running).await;
        assert!(d.since.is_some(), "{d:?}");
        assert!(d.restarts.is_some(), "{d:?}");
    }

    #[test]
    fn usec_to_secs_handles_unset() {
        assert_eq!(usec_to_secs(0), None);
        assert_eq!(usec_to_secs(u64::MAX), None);
        assert_eq!(usec_to_secs(1_792_915_200_123_456), Some(1_792_915_200));
    }
}
