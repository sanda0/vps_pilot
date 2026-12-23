// Package roles defines the dashboard user roles and what each may do.
//
// The roles are ordered: an admin can do everything an operator can, and an
// operator everything a viewer can.
//   - viewer: reads nodes, metrics, alerts, projects, runs, logs, backups and
//     cron jobs.
//   - operator: also runs and cancels commands, starts backups, rescans
//     projects and manages alerts.
//   - admin: also manages nodes (join tokens, keys, names, project search
//     settings), deletes projects and manages users.
package roles

// Role is a dashboard user's role, as stored in users.role.
type Role string

const (
	Viewer   Role = "viewer"
	Operator Role = "operator"
	Admin    Role = "admin"
)

var rank = map[Role]int{Viewer: 1, Operator: 2, Admin: 3}

// Valid reports whether r is one of the known roles.
func (r Role) Valid() bool {
	_, ok := rank[r]
	return ok
}

// Allows reports whether a user with role r may do what min requires. An
// unknown role allows nothing.
func (r Role) Allows(min Role) bool {
	have, ok := rank[r]
	return ok && have >= rank[min]
}

// Lowest returns the role that allows less. If either is unknown, so is the
// result, and it allows nothing.
func Lowest(a, b Role) Role {
	if a.Allows(b) {
		return b
	}
	return a
}
