module main

go 1.27.4

replace melato.org/trace => ../

require (
	melato.org/command v1.0.1
	melato.org/trace v0.0.0-00010101000000-000000000000
)

require gopkg.in/yaml.v2 v2.4.0 // indirect
