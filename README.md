# Yanic
```
__   __          _
\ \ / /_ _ _ __ (_) ___
 \ V / _` | '_ \| |/ __|
  | | (_| | | | | | (__
  |_|\__,_|_| |_|_|\___|
Yet another node info collector
```

[![status-badge](https://ci.codeberg.org/api/badges/14886/status.svg)](https://ci.codeberg.org/repos/14886/branches/main)

`yanic` is a respondd client that fetches, stores and publishes information about a Freifunk network. The goals:
* Generating JSON for [Meshviewer](https://github.com/ffrgb/meshviewer)
* Storing statistics in [InfluxDB](https://influxdata.com/) or [Graphite](https://graphiteapp.org/) to be analyzed by [Grafana](http://grafana.org/)
* Provide a little webserver for a standalone installation with a meshviewer

## How it works
In the first step Yanic sends a multicast message to the group `ff05::2:1001` and port `1001`.
Recently seen nodes that does not reply are requested via a unicast message.

## Documentation
Take a look at the [git](https://codeberg.org/FreifunkBremen/yanic/src/branch/main/docs) or [website](https://freifunkbremen.codeberg.page/yanic/)

# Installation
Take a look into the Documentation (see above) or for Quick Overview in [INSTALL.md](INSTALL.md).

If you like Docker you may want to take a look [here](https://github.com/christf/docker-yanic).

A container image for running Yanic in Docker is published to `ghcr.io/freifunkmuc/yanic` (built from the [Dockerfile](Dockerfile), runs as UID 65532, default command `serve --config /etc/yanic/yanic.conf`).
Tags: `main`, `sha-<commit>` and, for a git tag `vX.Y.Z+suffix`, `X.Y.Z-suffix` (`+` is not allowed in image tags).

## Configuration
Read comments in [config_example.toml](config_example.toml) for more information.

## Running
Yanic provides several commands:

### Usage
Run Yanic without any arguments to get the usage information:
```
A respondd client that fetches, stores and publishes information about a Freifunk network.

Usage:
  yanic [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  import      Imports global statistics from the given RRD files, requires InfluxDB
  query       Sends a query on the interface to the destination and waits for a response
  serve       Runs the yanic server
  version     print version of yanic

Flags:
  -h, --help                help for yanic
      --log-format string   log output in (json,text,human) (default "json")
      --log-level           Show log message starting at level (debug,info,warn,error) (default INFO)
      --log-source          log with line of code
      --timestamps          Enables timestamps for log output

Use "yanic [command] --help" for more information about a command.
```

#### Serve
Runs the yanic server
```
Usage:
  yanic serve [flags]

Examples:
yanic serve --config /etc/yanic.toml

Flags:
  -c, --config string   Path to configuration file (default "config.toml")
  -h, --help            help for serve

Global Flags:
      --log-format string   log output in (json,text,human) (default "json")
      --log-level           Show log message starting at level (debug,info,warn,error) (default INFO)
      --log-source          log with line of code
      --timestamps          Enables timestamps for log output
```

#### Query
Sends a query on the interface to the destination and waits for a response
```
Usage:
  yanic query <interfaces> <destination> [flags]

Examples:
yanic query "eth0,wlan0" "fe80::eade:27ff:dead:beef"

Flags:
  -h, --help        help for query
      --ip string   ip address which is used for sending (optional - without definition used the link-local address)
      --port int    define a port to listen (if not set or set to 0 the kernel will use a random free port at its own)
      --wait int    Seconds to wait for a response (default 1)

Global Flags:
      --log-format string   log output in (json,text,human) (default "json")
      --log-level           Show log message starting at level (debug,info,warn,error) (default INFO)
      --log-source          log with line of code
      --timestamps          Enables timestamps for log output
```

#### Import
Imports global statistics from the given RRD files, requires InfluxDB
```
Usage:
  yanic import <file.rrd> <site> <domain> [flags]

Examples:
yanic import --config /etc/yanic.toml olddata.rrd global global

Flags:
  -c, --config string   Path to configuration file (default "config.toml")
  -h, --help            help for import

Global Flags:
      --log-format string   log output in (json,text,human) (default "json")
      --log-level           Show log message starting at level (debug,info,warn,error) (default INFO)
      --log-source          log with line of code
      --timestamps          Enables timestamps for log output
```



## Communities using Yanic
* **Freifunk Aachen** uses InfluxDB, [Grafana](https://grafana.ffac.rocks), and [Meshviewer-FFM](https://map.aachen.freifunk.net).
* **Freifunk Bremen** uses InfluxDB, [Grafana](https://grafana.bremen.freifunk.net), and [Meshviewer](https://map.bremen.freifunk.net) with a patch to show state-version of `nodes.json`.
* **Freifunk Nord** uses [meshviewer](https://github.com/ffrgb/meshviewer) (commit 587740a) as frontend:  https://mesh.freifunknord.de/
* **Freifunk Hannover** uses [Grafana](https://stats.ffh.zone), InfluxDB, and [Meshviewer](https://hannover.freifunk.net/karte/).
* **Freifunk Rhein-Sieg e.V.** uses InfluxDB, [Grafana](https://grafana.freifunk-rhein-sieg.net/), [Meshviewer](https://map.freifunk-rhein-sieg.net/) - see [Github](https://github.com/Freifunk-Rhein-Sieg/Ansible-FFlo)
* **Freifunk Ingolstadt** uses InfluxDB, [Grafana](https://grafana.freifunk-ingolstadt.de/), [Meshviewer](https://map.freifunk-ingolstadt.de/) - see https://git.bingo-ev.de/freifunk/mapserver-docker

Do you know someone else using Yanic? Create a [pull request](https://codeberg.org/FreifunkBremen/yanic/issues/new?template=.github%2fISSUE_TEMPLATE%2fcommunity.md)!

## Related projects
Collecting data from respondd:
* [HopGlass Server](https://github.com/plumpudding/hopglass-server) written in Node.js

Respondd for servers:
* [mesh-announce](https://github.com/ffnord/mesh-announce) from ffnord
* [respondd](https://github.com/Sunz3r/ext-respondd) from Sunz3r


## License
This software is licensed under the terms of the [AGPL v3 License](LICENSE).
