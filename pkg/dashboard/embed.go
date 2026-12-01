package dashboard

import _ "embed"

// dashboardHTML is the read-only dashboard served by the manager.
//go:embed assets/dashboard.html
var dashboardHTML []byte
