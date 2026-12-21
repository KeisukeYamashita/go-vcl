package main

import (
	"fmt"
	"log"
	"os"

	"github.com/KeisukeYamashita/go-vcl/vcl"
)

type Config struct {
	ACLs     []ACL     `vcl:"acl,block"`
	Backends []Backend `vcl:"backend,block"`
}

type ACL struct {
	Name    string   `vcl:",label"`
	Entries []string `vcl:",flat"`
}

type Backend struct {
	Name  string `vcl:",label"`
	Host  string `vcl:".host"`
	Probe *Probe `vcl:".probe,block"`
}

type Probe struct {
	URL      string `vcl:".url"`
	Interval string `vcl:".interval"`
}

func main() {
	data, err := os.ReadFile("example/vcl.vcl")
	if err != nil {
		log.Fatal(err)
	}

	var cfg Config
	if errs := vcl.Decode(data, &cfg); len(errs) > 0 {
		log.Fatal(errs)
	}
	for _, acl := range cfg.ACLs {
		fmt.Println(acl.Name, acl.Entries)
	}
	for _, b := range cfg.Backends {
		fmt.Println(b.Name, b.Host)
		if b.Probe != nil {
			fmt.Println(b.Probe.URL, b.Probe.Interval)
		}
	}
}
