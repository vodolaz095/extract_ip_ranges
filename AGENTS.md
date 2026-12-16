# Agent Context: extract-ip-ranges

This repository contains a simple Go CLI tool that extracts IP address ranges from MaxMind GeoIP databases and outputs them as firewalld-rich-rule XML files.

## Project Structure

```
.
├── main.go        # Single source file, handles all logic
├── go.mod, go.sum # Go module definitions
├── Makefile       # Build automation (deps, build, clean, gb)
├── README.md      # Project documentation with usage examples
├── LICENSE        # MIT license
├── ru4.xml, ru6.xml  # GeoIP database XML files (not part of the tool)
└── build/         # Build artifacts directory
```

## Essential Commands

### Build & Runtime
- **Build binary**: `make build` (CGO enabled, outputs `build/extract-ip-ranges`)
- **Run binary**: `./build/extract-ip-ranges --help`
- **Debug build**: `make gb` (example: generates GB IP ranges)
- **Manual cross-platform build**: `export arch=<arch> make build`

### Dependencies
- `go mod tidy` before building
- GeoIP databases use CGO (libc bindings to MaxMindDB format)

## Architecture & Control Flow

The application consists of a single `main.go` file with this flow:

1. **Command-line flags** parsed via `flag`:
   - `-db`: path to MaxMind database (default: `/usr/share/GeoIP/dbip-country-lite.mmdb`)
   - `-country`: ISO country code filter (default: `GB`)
   - `-output`: output file/path (default: `/dev/stdout`)
   - `-6`: flag to use IPv6 addresses only
   - `-version`: version string

2. **Database**: Opens a `maxminddb.Reader` connected to the provided GeoIP database file

3. **Processing**: Iterates over `client.Networks()`, decodes each record, filters by:
   - ISO country code matching
   - IPv4/IPv6 prefix determination based on `-6` flag

4. **Output**: Writes firewalld-rich-rule XML with `<ipset type="hash:net">...</ipset>` structure

## Code Conventions & Patterns

- **Error handling**: `log.Fatalf()` for fatal errors
- **Logging**: `log.Printf()` for informational/debugging
- **Version**: Hard-coded variables at package level (`Version`, `Subversion`)
- **Imports**: Standard Go + `github.com/oschwald/maxminddb-golang/v2`
- **Parsing**: `flag` package for CLI arguments

## Gotchas & Non-Obvious Details

### Makefile quirks
- `arch` is auto-detected as `<platform>-<cpuarch>` (e.g., `x86_64` or `arm64`)
- `ver` is computed from: `major.minor.patch(git-log-count).commit-hash-arch`
- Example output: `0.1.25.c0519e6-x86_64`

### GeoIP database details
- Only ISO countries with entries are included (empty ISO codes skipped)
- Database format: MaxMindMMDB (requires CGO for field extraction)
- Output format: firewalld `hash:net` type ipset XML
- IPv6 entries are distinguished by `result.Prefix().Addr().Is6()`

### Run-time assumptions
- Requires GeoIP database in default location for standard `-db` flag
- Requires MaxMindDB library (CGO) which depends on libc

## Testing

The project does not include automated tests. To add Go unit tests:

```bash
mkdir -p build
echo "package main" > build/main_test.go
echo "func TestSomething(t *testing.T) {}" >> build/main_test.go
go test ./build
```

## Common Tasks

### Generate Russian IP ranges
```bash
make gb  # produces gb_6.xml and gb_4.xml
```

### Customize generation
```bash
./build/extract-ip-ranges --country=RU --output=ru.xml
```

#### Firewalld integration
See `README.md` for full whitelist deployment steps.

## Key Files to Reference

- **main.go**: Single source of truth - contains all processing logic
- **Makefile**: Build automation, include `gb` for examples
- **README.md**: Usage examples and deployment instructions

## Known Issues

None documented. Single-file simplicity reduces complexity.
