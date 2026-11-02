package ui

type Column struct {
	Name string
}

func getColumns() []Column {
	// for now just nodes, will obviously add others later
	return []Column{
		{Name: "name"},
		{Name: "file descriptors"},
		{Name: "erlang processes"},
		{Name: "memory"},
		{Name: "disk space"},
		{Name: "uptime"},
		{Name: "cores"},
	}
}
