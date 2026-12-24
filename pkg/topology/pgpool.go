package topology

type PgPoolTopology struct{ *BaseTopology }

func NewPgPoolTopology() *PgPoolTopology {
	bt := NewBaseTopology(
		"pgpool",
		"PostgreSQL 19 High Availability cluster with PgPool-II load balancer",
		[]string{"docker-compose-pgpool.yml"},
		[]string{"pgpool"},
	)
	bt.composeBuild = true
	return &PgPoolTopology{BaseTopology: bt}
}
