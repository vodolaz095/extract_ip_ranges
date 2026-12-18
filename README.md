extract_ip_ranges
============================

Simple CLI Utility to extract country IP range from MaxMind compatible databases.

```
Usage of extract_ip_ranges:
  -country string
    	ISO code of country to extract matching IP addresses' ranges (default "GB")
  -db string
    	path to database (default "/usr/share/GeoIP/dbip-country-lite.mmdb")
  -output string
    	file (or stdout) where to render firewalld zone file (default "/dev/stdout")
  -version
    	expose version and exit
```


Requirements
=============================

Install IP addresses database:

```shell
$ sudo dnf install dbip-lite-country.noarch
```

Installation
============================

Tested against Golang Compiler 1.27.5 on Fedora 45.

```shell
$ go install github.com/vodolaz095/extract_ip_ranges
```


How to whitelist address ranges by country for specific firewalld service
==============================

```shell
# 1. Generate IP ranges:

sudo extract_ip_ranges --6 --country=RU --output=/etc/firewalld/ipsets/RU-6.xml
sudo extract_ip_ranges --country=RU --output=/etc/firewalld/ipsets/RU-4.xml

# 2. Reload firewalld so lists are loaded
sudo firewall-cmd --reload

# 3. Reject rules with high priority are evaluated first
sudo firewall-cmd --permanent --zone=public --add-rich-rule='rule priority="-100" family="ipv4" service name="transmission-client" reject'
sudo firewall-cmd --permanent --zone=public --add-rich-rule='rule priority="-100" family="ipv6" service name="transmission-client" reject'

# 4. Allow rules with default priority are evaluated later
sudo firewall-cmd --permanent --zone=public --add-rich-rule='rule family="ipv4" source ipset="RU-4" service name="transmission-client" accept'
sudo firewall-cmd --permanent --zone=public --add-rich-rule='rule family="ipv6" source ipset="RU-6" service name="transmission-client" accept'

# 5. Reload to take effect
sudo firewall-cmd --reload
```
