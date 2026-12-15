//! Reads systemd services over D-Bus, for the `services` message. It only
//! lists units and reads properties, never calls a method that changes a
//! unit. See docs/PROTOCOL.md#services.

use zbus::zvariant::OwnedObjectPath;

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

    #[test]
    fn usec_to_secs_handles_unset() {
        assert_eq!(usec_to_secs(0), None);
        assert_eq!(usec_to_secs(u64::MAX), None);
        assert_eq!(usec_to_secs(1_792_915_200_123_456), Some(1_792_915_200));
    }
}
