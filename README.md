extract_ip_ranges
============================

Simple CLI Utility to extract country IP range from MaxMind compatible databases.

```
Usage of extract-ip-ranges:
  -country string
    	ISO code of country to extract matching IP addresses' ranges (default "GB")
  -db string
    	path to database (default "/usr/share/GeoIP/dbip-country-lite.mmdb")
  -output string
    	file (or stdout) where to render firewalld zone file (default "/dev/stdout")
  -version
    	expose version and exit
```
