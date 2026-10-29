package ui

type Column struct {
	Name  string
	Width int
}

func getColumns() []Column {
	// for now just nodes, will obviously add others later
	return []Column{
		{Name: "name", Width: 28},
		{Name: "file descriptors", Width: 18},
		{Name: "erlang processes", Width: 18},
		{Name: "memory", Width: 14},
		{Name: "disk space", Width: 14},
		{Name: "uptime", Width: 14},
		{Name: "cores", Width: 8},
	}
}
