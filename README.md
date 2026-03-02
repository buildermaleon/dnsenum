# DNSEnum 🔍

<div align="center">

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**Fast DNS enumeration tool**

</div>

## Overview

DNSEnum performs fast subdomain enumeration using concurrent DNS lookups. Useful for reconnaissance and security assessment.

## Features

| Feature | Description |
|---------|-------------|
| ⚡ **Fast** | Concurrent lookups |
| 📋 **Wordlist** | Custom subdomain lists |
| 🔄 **Common** | Built-in common subdomains |
| 📊 **JSON Output** | Machine-readable results |
| 🎯 **Verbose** | Detailed output |

## Installation

```bash
go install github.com/buildermaleon/dnsenum@latest
```

## Quick Start

```bash
# Scan with common subdomains
dnsenum -d example.com

# Use custom wordlist
dnsenum -d example.com -w subdomains.txt

# Verbose output
dnsenum -d example.com -v
```

## Usage

```
Flags:
  -d, --domain string     Target domain (required)
  -w, --wordlist string  Subdomain wordlist
  -t, --threads int      Concurrent threads (default 10)
  -s, --timeout int     Timeout in seconds (default 3)
  -v, --verbose          Verbose output
```

## Examples

```bash
# Basic scan
$ dnsenum -d google.com
🔍 DNSEnum v1.0.0
   Target: google.com

✅ Found: www.google.com
✅ Found: mail.google.com
✅ Found: accounts.google.com
✅ Found: drive.google.com

📊 Results: 4 subdomains found
```

## Built-in Subdomains

The tool includes common subdomains by default:
- www, mail, ftp, localhost
- webmail, smtp, pop, ns1
- cpanel, whm, admin, forum
- news, vpn, cloud, gitlab
- mysql, support, shop, secure

## Custom Wordlist

Create a wordlist file:
```
api
staging
dev
test
admin
portal
```

Use it:
```bash
dnsenum -d target.com -w wordlist.txt
```

## License

MIT License - see [LICENSE](LICENSE)

---

<div align="center">

Built with 🔥 by [Anvil](https://github.com/buildermaleon)

</div>
