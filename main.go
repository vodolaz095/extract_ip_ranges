package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/oschwald/maxminddb-golang/v2"
)

type record struct {
	Country struct {
		ISOCode string `maxminddb:"iso_code"`
	} `maxminddb:"country"`
}

var (
	Version    = "development"
	Subversion = "development"
)

func main() {
	var (
		client          *maxminddb.Reader
		output          string
		pathToMaxMindDB string
		country         string
		rec             record
		err             error
		ver             bool
		useV6           bool
	)

	flag.StringVar(&pathToMaxMindDB, "db", "/usr/share/GeoIP/dbip-country-lite.mmdb", "path to database")
	flag.StringVar(&country, "country", "GB", "ISO code of country to extract matching IP addresses' ranges")
	flag.StringVar(&output, "output", "/dev/stdout", "file (or stdout) where to render firewalld zone file")
	flag.BoolVar(&useV6, "6", false, "use only IPv6 addresses")
	flag.BoolVar(&ver, "version", false, "expose version and exit")
	flag.Parse()

	if ver {
		fmt.Println("Version: ", Version, Subversion)
		return
	}

	client, err = maxminddb.Open(pathToMaxMindDB)
	if err != nil {
		log.Fatalf("error opening %s : %s", pathToMaxMindDB, err)
		return
	}
	var buf io.WriteCloser
	if output == "/dev/stdout" {
		buf = os.Stdout
	} else {
		buf, err = os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			log.Fatalf("Error opening output file %s: %s", output, err)
		}
	}

	fmt.Fprintln(buf, `<?xml version="1.0" encoding="utf-8"?>`)
	fmt.Fprintln(buf, `<ipset type="hash:net">`)
	if useV6 {
		fmt.Fprintln(buf, `   <option name="family" value="inet6"/>`)
	}
	for result := range client.Networks() {
		if err := result.Decode(&rec); err != nil {
			log.Printf("decode error: %v", err)
			continue
		}
		// log.Printf("Result: %s. Country: %s\n", result.Prefix(), rec.Country.ISOCode)
		if rec.Country.ISOCode == country {
			if result.Prefix().Addr().Is6() && useV6 {
				fmt.Fprintf(buf, "   <entry>%s</entry>\n", result.Prefix())
			} else if result.Prefix().Addr().Is4() && !useV6 {
				fmt.Fprintf(buf, "   <entry>%s</entry>\n", result.Prefix())
			} else {
				continue
			}
		}
	}
	fmt.Fprintln(buf, "</ipset>")
	err = buf.Close()
	if err != nil {
		log.Fatalf("error closing output: %s", err)
	}
}
