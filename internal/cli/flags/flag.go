package flags

import "flag"

func Parse() *string {
	configpath := flag.String("config", "", "Config file")
	flag.Parse()
	return configpath
}
