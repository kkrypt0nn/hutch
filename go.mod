module github.com/kkrypt0nn/hutch

go 1.27.5

require (
	github.com/dustin/go-humanize v1.1.0
	github.com/gdamore/tcell/v3 v3.6.0
	github.com/michaelklishin/rabbit-hole/v3 v3.6.0
	sigs.k8s.io/yaml v1.6.0
)

replace github.com/michaelklishin/rabbit-hole/v3 => ./third_party/rabbit-hole

require (
	github.com/clipperhouse/displaywidth v0.11.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/gdamore/encoding v1.0.1 // indirect
	github.com/lucasb-eyer/go-colorful v1.5.0 // indirect
	go.yaml.in/yaml/v2 v2.4.5 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)
