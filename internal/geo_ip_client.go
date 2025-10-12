package trsense

import (
	"net/netip"

	"github.com/oschwald/geoip2-golang/v2"
	"github.com/sirupsen/logrus"
)

type GeoIPClient struct {
	db       *geoip2.Reader
	disabled bool
	log      *logrus.Logger
}

type GeoLocation struct {
	Country string
	City    string
}

func (c *GeoIPClient) setup() {
	db, err := geoip2.Open("./dbip.mmdb")
	if err != nil {
		c.disabled = true
		c.log.Errorf("failed to load geo IP db. disabled this feature: %v", err)
	} else {
		c.disabled = false
		c.db = db
	}
}

func (c *GeoIPClient) close() {
	if c.disabled {
		return
	}
	err := c.db.Close()
	if err != nil {
		c.log.Errorf("failed to close geo IP db: %v", err)
	}
}

func (c *GeoIPClient) getGeoLocation(ipString string) GeoLocation {
	location := GeoLocation{}
	if c.disabled {
		return location
	}
	ip, err := netip.ParseAddr(ipString)
	if err != nil {
		c.log.Errorf("failed to parse IP: %v", err)
		return location
	}
	country, err := c.db.Country(ip)
	if err != nil {
		c.log.Errorf("failed to find country geo data: %v", err)
		return location
	}
	if !country.HasData() {
		c.log.Debugf("no country geo data found for %s", ipString)
	} else {
		location.Country = country.Country.Names.English
	}
	city, err := c.db.City(ip)
	if err != nil {
		c.log.Errorf("failed to find city geo data: %v", err)
		return location
	}
	if !city.HasData() {
		c.log.Debugf("no city geo data found for %s", ipString)
	} else {
		location.City = city.City.Names.English
	}
	return location
}
