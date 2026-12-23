module github.com/spf13/cobra

go 1.15

// FIXME(thaJeztah): testing https://github.com/spf13/pflag/pull/575
replace github.com/spf13/pflag => github.com/thaJeztah/pflag v1.0.3-0.20261223115716-d7f3ff22cf79

require (
	github.com/cpuguy83/go-md2man/v2 v2.0.6
	github.com/inconshreveable/mousetrap v1.1.0
	github.com/spf13/pflag v1.1.1-0.20261223063911-e062cfe08ba7
	go.yaml.in/yaml/v3 v3.0.4
)
