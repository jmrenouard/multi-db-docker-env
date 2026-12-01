package topology

type InnoDBTopology struct{ *BaseTopology }

func NewInnoDBTopology() *InnoDBTopology {
	return &InnoDBTopology{
		BaseTopology: NewBaseTopology(
			"innodb",
			"MySQL 8.4 InnoDB Cluster with Group Replication and MySQL Router",
			[]string{"docker-compose-innodb-cluster.yml"},
			[]string{"innodb"},
		),
	}
}

func NewInnoDB97Topology() *InnoDBTopology {
	return &InnoDBTopology{
		BaseTopology: NewBaseTopology(
			"innodb97",
			"MySQL 9.7 InnoDB Cluster with Group Replication and HAProxy",
			[]string{"docker-compose-innodb97-cluster.yml"},
			[]string{"innodb97"},
		),
	}
}
