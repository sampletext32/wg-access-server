# Configuration

You can configure wg-access-server using environment variables, cli flags or a config file.

**The config file wins.** It is read last, so any setting it names overrides the same setting given
as a cli flag or an environment variable; among the other two, a cli flag overrides an environment
variable. Setting the same thing in both a file and the environment is the one thing to avoid: the
environment value is then simply ignored, which is how deployments end up with an admin account that
does not exist. The server warns at startup when it happens for the settings where that hurts most.

A setting written under the wrong heading is a related trap - `externalHost` belongs at the top
level, and under `wireguard:` it configures nothing. Keys the configuration has no home for are
ignored rather than refused, so that a file written for another version still starts, but the server
says at startup that it found one.

The default configuration should work out of the box if you're just looking to try it out.

The only required configuration is a wireguard private key.
You can generate a wireguard private key by [following the official docs](https://www.wireguard.com/quickstart/#key-generation).

TLDR:

```bash
wg genkey
```

The config file format is `yaml` and an example is provided [below](#the-config-file-configyaml).
A file that sets the same option twice is refused at start-up, naming both lines - one of the two
values would otherwise quietly win.

The format for specifying multiple values for options that allow it is:

- as commandline flags:
  - repeat the flag (e.g. `--dns-upstream 2001:db8::1 --dns-upstream 192.0.2.1`)
  - separate the values with a comma (e.g. `--dns-upstream 2001:db8::1,192.0.2.1`)
- as environment variables:
  - separate with a comma (e.g. `WG_DNS_UPSTREAM="2001:db8::1,192.0.2.1"`)
  - separate with a new line char (e.g. `WG_DNS_UPSTREAM=$'2001:db8::1\n192.0.2.1'`)
- in the config file as YAML list.

Here's what you can configure:

| Environment Variable                 | CLI Flag                            | Config File Path               | Required | Default (docker)                             | Description                                                                                                                                                                                                                                                                   |
| ------------------------------------ | ----------------------------------- | ------------------------------ | -------- | -------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `WG_CONFIG`                          | `--config`                          |                                |          |                                              | The path to a wg-access-server config.yaml file                                                                                                                                                                                                                               |
| `WG_LOG_LEVEL`                       | `--log-level`                       | `loglevel`                     |          | `info`                                       | The global log level                                                                                                                                                                                                                                                          |
| `WG_ADMIN_USERNAME`                  | `--admin-username`                  | `adminUsername`                |          | `admin`                                      | The admin account username                                                                                                                                                                                                                                                    |
| `WG_ADMIN_PASSWORD`                  | `--admin-password`                  | `adminPassword`                | Yes      |                                              | The admin account password                                                                                                                                                                                                                                                    |
| `WG_ADMIN_PASSWORD_FILE`             | `--admin-password-file`             |                                |          |                                              | Read the admin password from a file, e.g. a Docker secret mounted at `/run/secrets/...`. Trailing line breaks are removed. Exclusive with `WG_ADMIN_PASSWORD` / `adminPassword`: setting both stops the server.                                                               |
| `WG_PORT`                            | `--port`                            | `port`                         |          | `8000`                                       | The port the web ui will listen on (http)                                                                                                                                                                                                                                     |
| `WG_HTTP_HOST`                       | `--http-host`                       | `httpHost`                     |          | `` (all hosts)                               | Hostname or IP address to bind the HTTP server to. If left empty, the HTTP server will listen on all IP addresses on all available network interfaces.                                                                                                                                |
| `WG_HTTP_ENABLED`                    | `--[no-]http-enabled`               | `httpEnabled`                  |          | `true`                                       | Serve the web UI over plain HTTP on `port` as well. Disable it (`--no-http-enabled`) to serve the UI over HTTPS only: the UI hands out client configurations including private keys, which travel unencrypted over HTTP unless something in front of the server terminates TLS. Disabling both this and `https.enabled` is refused at startup.                                          |
| `WG_EXTERNAL_HOST`                   | `--external-host`                   | `externalHost`                 |          |                                              | The external domain for the server (e.g. www.mydomain.com)                                                                                                                                                                                                                    |
| `WG_STORAGE`                         | `--storage`                         | `storage`                      |          | `sqlite3:///data/db.sqlite3`                 | A storage backend connection string. See [storage docs](./storage.md)                                                                                                                                                       |
| `WG_TRUSTED_PROXIES`                 | `--trusted-proxies`                 | `trustedProxies`               |          |                                              | Networks (CIDR or a bare address, comma separated) that requests reach this server through. Only for a request from one of them is `X-Forwarded-For` believed, and the client's own address is then what the logs, the audit trail and the session list report. Empty: the address a request connected from is used, which behind a reverse proxy is the proxy                                                                                                                                                                                                       |
| `WG_ENABLE_METADATA`                 | `--enable-metadata`                 | `enableMetadata`               |          | `true`                                       | Turn on collection of device metadata logging. Includes last handshake time and RX/TX bytes only.                                                                                                                                                                             |
| `WG_ENABLE_DEVICE_METRICS`           | `--enable-device-metrics`           | `enableDeviceMetrics`          |          | `false`                                      | Expose device-level Prometheus metrics on `/metrics`. Requires `enableMetadata` to provide data.                                                                                                                                                                              |
| `WG_METRICS_BASIC_AUTH_USERNAME`     | `--metrics-basic-auth-username`     | `metrics.basicAuth.username`   |          |                                              | Username required when accessing `/metrics`. Leave empty to keep the endpoint unauthenticated.                                                                                                                                                                                |
| `WG_METRICS_BASIC_AUTH_PASSWORD_HASH` | `--metrics-basic-auth-password-hash` | `metrics.basicAuth.passwordHash` |          |                                              | Bcrypt hash of the password required for `/metrics`. Use together with the username to protect the endpoint.                                                                                                                                                                 |
| `WG_METRICS_MAX_DEVICE_SERIES`       | `--metrics-max-device-series`       | `metrics.maxDeviceSeries`      |          | `1000`                                       | Maximum number of devices exported as individual `{device,owner}` series on `/metrics`. Device names and owners are user controlled, so this caps the cardinality an individual user can cause. Set to `0` to export only aggregate device metrics, or to a negative value for no limit. Dropped devices are counted in `wg_access_server_device_metrics_series_dropped`.                                       |
| `WG_ENABLE_INACTIVE_DEVICE_DELETION` | `--enable-inactive-device-deletion` | `enableInactiveDeviceDeletion` |          | `false`                                      | Enable/Disable the automatic deletion of inactive devices.                                                                                                                                                                                                                    |
| `WG_INACTIVE_DEVICE_GRACE_PERIOD`    | `--inactive-device-grace-period`    | `inactiveDeviceGracePeriod`    |          | `8760h` (1 Year)                             | The duration after which inactive devices are automatically deleted, if automatic deletion is enabled. A device is inactive if it has not been connected to the server for longer than the inactive device grace period. The duration format is the go duration string format |
| `WG_MAX_DEVICES_PER_USER`            | `--max-devices-per-user`            | `maxDevicesPerUser`            |          | `0` (no limit)                               | Maximum number of devices a single user may create. Admins are not exempt: the limit is about the addresses in the VPN subnet, not about trust. Deleting a device frees its slot again.                                                                                                  |
| `WG_ENABLE_API_TOKENS`               | `--enable-api-tokens`               | `enableApiTokens`              |          | `false`                                      | Let users create tokens for using the API from scripts, see [API tokens](./auth.md#api-tokens). A token keeps working until it expires or is revoked, independent of the web session it was created in. |
| `WG_API_TOKEN_MAX_LIFETIME`          | `--api-token-max-lifetime`          | `apiTokenMaxLifetime`          |          | `0` (no cap)                                 | The longest an API token works, counted from its creation, e.g. `720h`, and at least `1m`. With a cap, a token has to be created with an expiry within it, and every token - those made before the cap was set too - stops working once it is older than the cap, whatever expiry it was given. See [API tokens](./auth.md#api-tokens) and [How long access outlasts a removal](./auth.md#how-long-access-outlasts-a-removal). The duration format is the go duration string format |
| `WG_FILENAME        `                | `--filename`                        | `filename`                     |          | `WireGuard`                                  | Change the name of the configuration file the user can download (Do not include the '.conf' extension )                                                                                                                                                                       |
| `WG_WIREGUARD_ENABLED`               | `--[no-]wireguard-enabled`          | `wireguard.enabled`            |          | `true`                                       | Enable/disable the wireguard server. Useful for development on non-linux machines.                                                                                                                                                                                            |
| `WG_WIREGUARD_INTERFACE`             | `--wireguard-interface`             | `wireguard.interface`          |          | `wg0`                                        | The wireguard network interface name                                                                                                                                                                                                                                          |
| `WG_WIREGUARD_PRIVATE_KEY`           | `--wireguard-private-key`           | `wireguard.privateKey`         | Yes      |                                              | The wireguard private key. This value is required and must be stable. If this value changes all devices must re-register.                                                                                                                                                     |
| `WG_WIREGUARD_PRIVATE_KEY_FILE`      | `--wireguard-private-key-file`      |                                |          |                                              | Read the wireguard private key from a file, e.g. a Docker secret. Trailing line breaks are removed. Exclusive with `WG_WIREGUARD_PRIVATE_KEY` / `wireguard.privateKey`. An empty file is an error rather than a reason to generate a new key.                                 |
| `WG_WIREGUARD_PORT`                  | `--wireguard-port`                  | `wireguard.port`               |          | `51820`                                      | The wireguard server port (udp)                                                                                                                                                                                                                                               |
| `WG_WIREGUARD_MTU`                   | `--wireguard-mtu`                   | `wireguard.mtu`                |          | `1420`                                       | The maximum transmission unit (MTU) to be used on the server-side interface. Must be 1-65535. The MSS of the clients' connections is lowered to it, so that answers fit the tunnel even when a client's own MTU is larger. There is no separate switch for the clamp: it is on whenever this server sets up firewall rules, the embedded WireGuard is enabled, and the MTU leaves room for the smallest MSS (536). The clamp only ever lowers an MSS: a client that already advertises less keeps its value. At the default of 1420 it is 1380 for IPv4 and 1360 for IPv6, so a client on an ordinary 1500-byte link - which advertises 1460 - is brought down to 1380, by 80 bytes.                                                                                                                                                                                                  |
|                                      |                                     | `wireguard.preUp`              |          |                                              | Shell commands run before the WireGuard interface is created. See [Lifecycle commands](#lifecycle-commands). Config file only.                                                                                                                                                |
|                                      |                                     | `wireguard.postUp`             |          |                                              | Shell commands run after the interface is up and the firewall rules are in place. Config file only.                                                                                                                                                                          |
|                                      |                                     | `wireguard.preDown`            |          |                                              | Shell commands run on shutdown while the interface still exists. Config file only.                                                                                                                                                                                           |
|                                      |                                     | `wireguard.postDown`           |          |                                              | Shell commands run on shutdown after the interface is gone. Config file only.                                                                                                                                                                                                |
| `WG_AMNEZIA_HEADER_PROTECTION_KEY`  | `--amnezia-header-protection-key`  | `amnezia.server.headerProtectionKey` |          |                                              | The AmneziaWG header protection key (base64); generate it with `awg genkey`. Every client needs it. It must stay stable - a new key means every client configuration has to be downloaded again. The rest of the profile is config file only, see [AmneziaWG](#amneziawg). |
| `WG_AMNEZIA_HEADER_PROTECTION_KEY_FILE` | `--amnezia-header-protection-key-file` |                                  |          |                                              | Read the header protection key from a file, e.g. a Docker secret. Trailing line breaks are removed. Exclusive with the value above. |
| `WG_VPN_CIDR`                        | `--vpn-cidr`                        | `vpn.cidr`                     |          | `10.44.0.0/24`                               | The VPN IPv4 network range. VPN clients will be assigned IP addresses in this range. Set to `0` to disable IPv4.                                                                                                                                                              |
| `WG_IPV4_NAT_ENABLED`                | `--vpn-nat44-enabled`               | `vpn.nat44`                    |          | `true`                                       | Enable or disable NAT for IPv4                                                                                                                                                                                                                                                |
| `WG_IPV6_NAT_ENABLED`                | `--vpn-nat66-enabled`               | `vpn.nat66`                    |          | `true`                                       | Enable or disable NAT for IPv6                                                                                                                                                                                                                                                |
| `WG_VPN_CLIENT_ISOLATION`            | `--vpn-client-isolation`            | `vpn.clientIsolation`          |          | `false`                                      | Prevent VPN clients from sending traffic to one another                                                                                                                                                                                                                      |
| `WG_VPN_CIDRV6`                      | `--vpn-cidrv6`                      | `vpn.cidrv6`                   |          | `fd48:4c4:7aa9::/64`                         | The VPN IPv6 network range. VPN clients will be assigned IP addresses in this range. Set to `0` to disable IPv6.                                                                                                                                                              |
| `WG_VPN_CIDRV6`                      | `--vpn-cidrv6`                      | `vpn.cidrv6`                   |          | `fd48:4c4:7aa9::/64`                         | The VPN IPv6 network range. VPN clients will be assigned IP addresses in this range. Set to `0` to disable IPv6.                                                                                                                                                              |
| `WG_VPN_GATEWAY_INTERFACE`           | `--vpn-gateway-interface`           | `vpn.gatewayInterface`         |          | _default gateway interface (e.g. eth0)_      | The VPN gateway interface. VPN client traffic will be forwarded to this interface.                                                                                                                                                                                            |
| `WG_VPN_ALLOWED_IPS`                 | `--vpn-allowed-ips`                 | `vpn.allowedIPs`               |          | `0.0.0.0/0, ::/0`                            | Allowed IPs that clients may route through this VPN. This is set in the client's WireGuard configuration and enforced by the server firewall.                                                                                                                                 |
| `WG_VPN_FIREWALL`                    | `--vpn-firewall`                    | `vpn.firewall`                 |          | `iptables`                                   | How the forwarding rules are set up: `iptables`, `nftables` or `none`. See [Firewall](#firewall).                                                                                                                                                                             |
| `WG_VPN_DISABLE_IPTABLES`            | `--vpn-disable-iptables`            | `vpn.disableIPTables`          |          | `false`                                      | Deprecated: the same as `vpn.firewall: none`.                                                                                                                                                                                                                                 |
| `WG_DNS_ENABLED`                     | `--[no-]dns-enabled`                | `dns.enabled`                  |          | `true`                                       | Enable/disable the embedded DNS proxy server. This is enabled by default and allows VPN clients to avoid DNS leaks by sending all DNS requests to wg-access-server itself.                                                                                                    |
| `WG_DNS_UPSTREAM`                    | `--dns-upstream`                    | `dns.upstream`                 |          | _resolvconf autodetection or Cloudflare DNS_ | The upstream DNS servers to proxy DNS requests to. An address may name a port (e.g. `192.0.2.1:5353` or `[2001:db8::1]:5353`), otherwise port 53 is used. The first upstream is preferred; one that fails is skipped for 30 seconds so a dead resolver does not slow down every query. By default the host machine's resolveconf configuration is used to find its upstream DNS server, with a fallback to Cloudflare.                                                                                            |
| `WG_DNS_CACHE_SIZE`                  | `--dns-cache-size`                  | `dns.cacheSize`                |          | `10000`                                      | How many DNS responses the embedded DNS proxy keeps in its cache. The cache is filled by what the clients query, so it is bounded and drops the least recently used entries once it is full. Set to `0` to disable caching.                                                                    |
| `WG_DNS_DOMAIN`                      | `--dns-domain`                      | `dns.domain`                   |          |                                              | A domain to serve configured devices authoritatively. Queries for names in the format <device>.<user>.<domain> will be answered with the device's IP addresses.                                                                                                               |
| `WG_CLIENTCONFIG_DNS_SERVERS`        | `--clientconfig-dns-servers`        | `clientConfig.dnsServers`      |          |                                              | DNS servers (one or more IP addresses) to write into the client configuration file. Are used instead of the servers DNS settings, if set.                                                                                                                                     |
| `WG_CLIENTCONFIG_DNS_SEARCH_DOMAIN`  | `--clientconfig-dns-search-domain`  | `clientConfig.dnsSearchDomain` |          |                                              | DNS search domain to write into the client configuration file.                                                                                                                                                                                                                |
| `WG_CLIENTCONFIG_MTU`                | `--clientconfig-mtu`                | `clientConfig.mtu`             |          |                                              | The maximum transmission unit (MTU) to write into the client configuration file. If left empty, a sensible default is used.
| `WG_CLIENTCONFIG_PERSISTENT_KEEPALIVE` | `--clientconfig-persistent-keepalive` | `clientConfig.PersistentKeepalive` |          | `0`                                          | The default persistent keepalive interval for all clients (in seconds). Can be overridden per device in the web UI at creation time.                                                                                                                                                   |
| `WG_HTTPS_ENABLED`                   | `--https-enabled`                   | `https.enabled`                |          | `true`                                       | Enable HTTPS for the web UI.                                                                                                                                                                                                                                                  |
| `WG_HTTPS_CERT_FILE`                 | `--https-cert-file`                 | `https.certFile`               |          | `/data/wg-access-server.crt`                 | Path to the TLS certificate file. If the file does not exist, a self-signed certificate is generated for `localhost`, every address configured on the machine (LAN and VPN address) and `externalHost`. The docker image points this into the `/data` volume so the certificate survives a recreated container.                                                                                                                                                                               |
| `WG_HTTPS_KEY_FILE`                  | `--https-key-file`                  | `https.keyFile`                |          | `/data/wg-access-server.key`                 | Path to the TLS private key file. If the file does not exist, it is generated together with the self-signed certificate.                                                                                                                                                                               |
| `WG_HTTPS_PORT`                      | `--https-port`                      | `https.port`                   |          | 8443                                         | Port for HTTPS server.                                                                                                                                                                                                                                                        |
| `WG_HTTPS_HOST`                      | `--https-host`                      | `https.host`                   |          | ``  (listen all hosts)                       | Hostname or IP address to bind the HTTPS server to. If left empty, the HTTPS server will listen on all IP addresses on all available network interfaces.                                                                                                                      |
|                                      |                                     | `branding.colors.primary`      |          |                                              | Main colour of the web UI as `#rrggbb`. See [Branding](#branding). Config file only. |
|                                      |                                     | `branding.colors.secondary`    |          |                                              | Second colour of the web UI. Defaults to the main one. Config file only. |
|                                      |                                     | `branding.logoFile`            |          |                                              | Path to a logo for the web UI. Config file only. |

## Access policies

A policy names the networks the devices of the people in it may reach, instead of `vpn.allowedIPs`:

```yaml
vpn:
  allowedIPs: ["0.0.0.0/0", "::/0"] # everybody who is in no policy
  policies:
    contractors:
      allowedIPs: ["10.0.5.0/24"]
    staff:
      allowedIPs: ["10.0.0.0/8", "192.168.0.0/16"]
```

Who is in which policy is decided by the identity provider - see
[policyMapping](./auth.md#access-policies). Somebody in several policies may reach the networks of
all of them; somebody in none keeps `vpn.allowedIPs`, which is what every device had before policies
existed.

A policy has to name at least one network. To give somebody `vpn.allowedIPs`, leave them out of
every policy rather than writing a policy with nothing in it - the server refuses to start on one,
because an empty list is far more often a mistake in the file than a deliberate "reaches nothing".

The server also refuses to start when a rule names a policy that is not configured here, and warns
about a policy that no rule puts anybody in. A policy name may hold letters, digits and underscores,
at most 32 of them: it becomes part of a firewall set name.

### What the rules look like

Policies need `vpn.firewall: nftables`, and the server refuses to start with any other backend. Each
policy becomes a set of the addresses of its members' devices, with the [networks behind
them](https://github.com/freifunkMUC/wg-access-server#networks-behind-a-device), and a rule per
network:

```
set policy_contractors_ip { type ipv4_addr; flags interval; auto-merge; elements = { 10.44.0.2 } }

ip saddr 10.44.0.0/24 ip daddr 10.44.0.1 accept          # the server itself, for everybody
ip saddr @policy_contractors_ip ip daddr 10.0.5.0/24 accept
ip saddr @members_ip reject                              # a member reaches nothing else
ip saddr 10.44.0.0/24 ip daddr 0.0.0.0/0 accept          # everybody who is in no policy
```

The rule count therefore follows the number of policies, not the number of devices: a thousand
devices change what is in the sets, not how many rules there are. iptables has no such lookup - it
would need a rule per device and network - which is why policies are nftables only.

Two things every member keeps whatever their policy says: the **server's own addresses**, because
that is where the embedded DNS proxy answers, and whatever `vpn.allowedIPs` reaches is *not* among
them - a policy replaces that list rather than adding to it.

**A policy restricts per address family.** On a server with IPv4 and IPv6, a policy that names IPv4
networks only lets its members reach those over IPv4, and over IPv6 nothing but the server - not
what `vpn.allowedIPs` opens over IPv6. To let them out over IPv6 too, name IPv6 networks in the
policy.

The rules are rebuilt when a device is added, changed or removed, and when somebody signs in, since
that is when their policies can change. On Postgres every replica hears about both. A device that
may not connect - blocked, or past its expiry - is in no set: it has no peer, so nothing can come
from its address.

## Firewall

wg-access-server sets up the rules that forward the clients' traffic to the networks in
`vpn.allowedIPs` and reject everything else they send, isolate the clients from each other with
`vpn.clientIsolation`, and masquerade their traffic on the gateway interface (`vpn.nat44`,
`vpn.nat66`). `vpn.firewall` decides how:

- **`iptables`** (default) - chains of its own, `WG_ACCESS_SERVER_FORWARD` and
  `WG_ACCESS_SERVER_POSTROUTING`, for IPv4 and IPv6, and `WG_ACCESS_SERVER_MSS` in the mangle table
  for the MSS clamp. The MSS clamp (`wireguard.mtu`) needs the kernel module `xt_TCPMSS`; without it
  the server starts without the clamp and logs a warning.
- **`nftables`** - one table of its own, `inet wg_access_server`, for IPv4 and IPv6. It is replaced
  as a whole on every start, in a single transaction, and uses native nftables only. Choose it on
  hosts that manage their firewall with `nft`, or whose kernel lacks the iptables compatibility
  modules: the iptables in the Docker image writes to nftables, too, but needs those modules for
  `REJECT` and `MASQUERADE`. Outside of Docker, it needs the `nft` command.
- **`none`** - wg-access-server does not touch the firewall, for setups that manage it themselves.

The MSS clamp needs the `TCPMSS` target. The `iptables` backend uses the kernel module `xt_TCPMSS`
(`CONFIG_NETFILTER_XT_TARGET_TCPMSS`); only the userspace part of it ships with the `iptables`
package. This applies to `iptables-nft` as well, which is what the Docker image uses: it renders the
target as `xt target "TCPMSS"` and goes through the same module. Only the `nftables` backend is not
affected, as it has the target of its own.

Both backends set up the same rules. Switching between `iptables` and `nftables` removes the rules
of the other one, so no old reject keeps applying next to the new rules. `none` leaves any rules of
an earlier start in place.

Accepting a packet only ends the chain it is in. Another firewall on the host - firewalld, ufw,
Docker's own rules - can still drop what wg-access-server accepts, with either backend. If clients
can connect but reach nothing, look there.

## Lifecycle commands

`wireguard.preUp`, `postUp`, `preDown` and `postDown` run shell commands around the lifecycle of the
WireGuard interface, like the options of the same name in a `wg-quick` configuration. The typical use
is a route that wg-access-server does not set up itself:

```yaml
wireguard:
  postUp:
    - "ip route add 192.168.178.0/24 dev %i"
  preDown:
    - "ip route del 192.168.178.0/24 dev %i"
```

- `%i` is replaced with the interface name, which is also passed to the command as `$WG_INTERFACE`.
- The commands of a phase run in order, through `sh -c`. A failing `preUp` or `postUp` command stops
  the server: a network that is only half set up is not what you asked for. A failing `preDown` or
  `postDown` command is logged, the shutdown continues.
- `preUp` runs before the interface is created, `postUp` after the firewall rules are in place,
  `preDown` while the interface still exists and `postDown` once it is gone.
- Nothing runs when the embedded WireGuard server is disabled - there is no interface then.

These commands run as the user the server runs as, which is root in most deployments. They can
therefore **only be set in the config file**, never through a flag or an environment variable, and
wg-access-server refuses to run them - and refuses to start - unless the config file is writable by
its owner alone and owned either by root or by the user running the server.

## Branding

The web UI and the sign-in pages can have your colours and your logo. These settings are only read
from the config file:

```yaml
branding:
  colors:
    primary: "#1b5e20"   # the bar and the buttons
    secondary: "#4e342e" # the less important buttons, default: the primary colour
  logoFile: /branding/logo.svg
```

- Colours are written as `#rrggbb`, in quotes: without them YAML takes the `#` for a comment and the
  setting is empty. There is one pair for light and dark mode: in dark mode they are
  made lighter where text would be hard to read. A colour that is hard to read on white is only
  reported in the log.
- The logo is a PNG, WebP or SVG image of at most 256 KiB. It replaces the key next to the name and
  is read once, when the server starts. In a container, mount it.
- Anybody who can reach the web UI can load the colours and the logo, also without signing in.
- A mistake in these settings keeps the server from starting.

The footer that names the developers and links to the source is always shown.

## AmneziaWG

AmneziaWG is a WireGuard fork with traffic obfuscation. Its parameters have to
agree between the server and every client, so one profile feeds both. Without
an `amnezia:` section the server speaks plain WireGuard - which works, but is
easy to detect - and says so at startup.

| Section | Fields | Where it goes |
|---|---|---|
| `shared` | `s1`-`s4`, `h1`-`h4`, `randomTrailers`, `disableCookies`, `contentPaddingAddition` | the server's interface **and** every client configuration - these change what the receiver accepts |
| `server` | `headerProtectionKey` | kept like a secret on the server, and put into every client configuration: a client without it cannot read a single packet |
| `client` | `jc`, `jmin`, `jmax`, `i1`-`i5`, the timing values | client configurations only - these only shape what the client sends |

```yaml
filename: AmneziaWG
wireguard:
  interface: awg0
  mtu: 1380
clientConfig:
  mtu: 1380
amnezia:
  server:
    headerProtectionKey: "<awg genkey output>"
  shared:
    s1: 40
    s2: 50
    s3: 24
    s4: 16
    h1: "1"
    h2: "2"
    h3: "3"
    h4: "4"
    randomTrailers: true
    disableCookies: true
  client:
    jc: 8
    jmin: 8
    jmax: 80
    i1: "<b 0xc00000000108><r 8><b 0x0000><r 900>"
    i2: "<b 0x16fefd00000000000000000000><r 80><t>"
    rekeyAfterTime: "90-150"
    rekeyTimeout: "5-10"
    keepaliveTimeout: "8-12"
    maxHandshakeAttempts: "6-12"
```

Those are the values our own node mesh runs, and each one has a reason:

- `h1`-`h4` are the values the receiver accepts as the four message types, and
  1-4 keeps AmneziaWG's defaults. Wide custom ranges look stronger than they
  are: with random trailers on, the receive classifier tries a data packet as
  a handshake first, and a hit on the range sends it down the handshake path,
  where it is dropped without a trace. Measured: 10^8-wide ranges cost about
  13% of the packets round trip, 10^6-wide about 0.1%, 1-4 none. With
  `headerProtectionKey` set the type field is encrypted with a fresh keystream
  per packet anyway, so what goes on the wire is masked whatever `h` says.
- `s4` is prepended to every data packet and carries the header-protection
  nonce, which is why it has to be at least 12.
- `randomTrailers` pads every packet to a random size below the largest one
  seen so far. It is the strongest size obfuscation the protocol has, and it
  roughly doubles the traffic on small packets. `disableCookies` removes one
  packet type from the fingerprint.
- `i1` and `i2` are custom signature packets sent before the handshake - here
  one that looks like a QUIC Initial and one like a DTLS ClientHello, so the
  first packets of a flow look like the protocol a censor expects on that port.
  The tag language is `<b 0xHEX>` static bytes, `<r N>` random, `<rd N>` random
  digits, `<rc N>` random letters and `<t>` the current time.

The client MTU has to match the server's. AmneziaWG spends more per packet than
WireGuard - 32 bytes of header, `s4` of transport padding, up to 15 bytes of
16-byte alignment, plus UDP and IP - so a 1500-byte path leaves 1424 bytes for
the tunnel at `s4: 16`. 1380 keeps a margin; `ping -M do -s $((mtu - 28))`
proves a path. Set `clientConfig.mtu` to the same value: with no value there a
client file carries no `MTU` line and the client falls back to its own default.

The profile is validated at startup, and the server refuses to run with one
that cannot work: `jmin` above `jmax`, a header protection key with `s1`-`s4`
below 12, `s1`-`s4` above 65535, overlapping `h` ranges, a range or a signature
packet the client's parser would reject, `contentPaddingAddition` without
`randomTrailers`, or junk packets as large as the MTU.

The header protection key is stored like the WireGuard private key, but it is
not a per-device secret: every client configuration contains it, because
AmneziaWG encrypts the packet header with a key both ends have. Keep it stable
across restarts - a new key means every client configuration has to be
downloaded again. `amnezia.server.headerProtectionKey`,
`WG_AMNEZIA_HEADER_PROTECTION_KEY` and the `_FILE` variant are equivalent.

A client older than AmneziaWG 3.1 cannot talk to this server, and it fails
silently, exactly like a wrong key: it does not recognise the packets. Check
the client version before blaming the parameters.

The server can use AmneziaWG's Linux kernel module (`amneziawg-dkms`) as its
dataplane. On Linux it creates the module's own device (`type amneziawg`,
netlink family `amneziawg`, version 3 or newer) and falls back to the embedded
userspace implementation when the module is not installed, not loaded, too old
or the link cannot be created. Both speak the same protocol; the fallback is
logged once at startup as `dataplane: userspace (kernel device unavailable: …)`,
and a successful kernel start as `dataplane: kernel (…)`. There is no
configuration setting for this - like `wg-embed`, the server always tries the
kernel device first.

The module is a property of the node, not of the container: install it there
(DKMS) and let the node load it. `/dev/net/tun` and `NET_ADMIN` are enough for
the container in both cases; `SYS_MODULE` and `/lib/modules` are not required.
The kernel dataplane does the crypto in-kernel, without a TUN copy, and is the
cheaper of the two per packet.

If the module is loaded but the server keeps falling back, the log line names
the reason (for example an old module version reporting netlink family version 2).

## VLESS (REALITY)

VLESS is the second protocol this server can speak. It runs **next to**
AmneziaWG rather than instead of it: every device gets a WireGuard key pair
and a VLESS user id, and one exported document carries both, so a client
imports a device once and can use either protocol.

The server runs Xray as a child process. The binary has to be in the image or
on the `PATH` (`vless.binary`), and users are added and removed through its
management API - a device gaining or losing access never restarts the process,
so nobody's session drops because somebody else added a device.

```yaml
vless:
  enabled: true
  listenPort: 10443          # inside the container; the service publishes 443
  apiPort: 10085             # loopback management API
  publicHost: vless.example.com   # the name people see; dialled unless publicIP is set
  publicIP: ""               # optional: the address clients dial (mobile clients need it)
  publicPort: 443
  coverHost: www.example.com      # what the server pretends to be (the SNI)
  shortId: "106349f5e72cdab8"
  flow: xtls-rprx-vision
  fingerprint: firefox
  realityPrivateKey: "<xray x25519 private key>"
```

| Field | Meaning |
|---|---|
| `publicHost` | the name people see for the server; it is **not** the cover host. One of `publicHost`/`publicIP` must be set |
| `publicIP` | the address clients actually dial, when set. Mobile clients start Xray *inside* the tunnel, so they cannot resolve the server's name to build it; leave `publicHost` as the display name |
| `publicPort` | the port a client connects to, normally 443 |
| `coverHost` | a real HTTPS site the server impersonates: the client sends it as the SNI, and an unauthenticated handshake is relayed to it, so a prober sees that site's own certificate |
| `shortId`, `realityPrivateKey` | the REALITY identity. The public key is derived from the private one, so only the private one is configured. Changing either invalidates every configuration that was handed out |
| `flow` | `xtls-rprx-vision` (the default). REALITY needs a flow, so it is never empty while enabled |
| `fingerprint` | the uTLS fingerprint the client presents; it shapes the handshake, not the server |

Generate the key pair with `xray x25519` and keep the private half in a secret
(`WG_VLESS_REALITY_PRIVATE_KEY_FILE`, as for the WireGuard key). The server
refuses to start with a key that does not decode, a cover host that equals the
public one, a short id that is not hexadecimal, or neither `publicHost` nor
`publicIP` set: each of those produces configurations that simply do not connect.

### Reaching it behind a proxy

REALITY terminates TLS itself, so whatever is in front must pass the bytes
through and must not terminate. Behind traefik that is an `IngressRouteTCP`
that matches the cover host's SNI:

```yaml
apiVersion: traefik.io/v1alpha1
kind: IngressRouteTCP
spec:
  entryPoints: [websecure]
  routes:
    - match: HostSNI(`www.example.com`)
      services:
        - name: wg-vpn-example-vless
          port: 443
  tls:
    passthrough: true
```

traefik evaluates TCP routers before HTTP ones on the same entrypoint, so the
existing HTTPS sites are unaffected - as long as no HTTP router names that SNI.
One cover host per cluster entrypoint: two releases cannot claim the same one.

### What VLESS does not do

`vpn.policies`, `vpn.clientIsolation` and the per-device firewall rules are
built from the device's address in the tunnel. A VLESS user has none - the
connection terminates in Xray and leaves from the pod - so those controls apply
to the AmneziaWG path only. VLESS traffic is still counted per device, and a
device that is disabled, expired or deleted loses its VLESS user at once.

What it *does* do is forward. Xray v26 blocks private and reserved addresses
from a VLESS inbound by default, which is the right default for a proxy exposed
to strangers and the wrong one here: the WireGuard side forwards whatever
`vpn.allowedIPs` allows, the tunnel's own resolver and the cluster's addresses
included, and a second protocol that refuses part of the same address space
would behave unlike the first for no visible reason. The rendered `freedom`
outbound therefore carries an unconditional `allow` rule, Xray's documented way
of switching that policy off. The consequence is worth stating: a VLESS user can
reach anything the pod can reach, exactly as an AmneziaWG user can.

## The client configuration

A server with an AmneziaWG profile hands its configuration over in AmneziaVPN's
own format, not as a `.conf`:

- **File:** `<externalHost>.json`, the document AmneziaVPN imports. It carries
  the server name, so the app lists `vpn.example.com` instead of inventing
  "Server 1".
- **QR:** a short series of codes (two to four for the profiles here). The
  app's reader shows no progress while scanning and reacts only after the last
  code, so the dialog numbers them and cycles through them every two seconds,
  with a bar under the code showing the remaining time. The phone only has to
  be pointed at the screen; no button has to be pressed. Each code is one
  400-byte piece of the compressed document in AmneziaVPN's chunk format
  (magic 1984, chunk count, index, length, data).

A server without an AmneziaWG profile still hands out a plain `.conf`, and a
single QR code of its text, which WireGuard clients import.

## The Config File (config.yaml)

Here's an example config file to get started with.

```yaml
loglevel: info
storage: sqlite3:///data/db.sqlite3
wireguard:
  privateKey: "<some-key>"
dns:
  upstream:
    - "2001:678:e68:f000::"
    - "2001:678:ed0:f000::"
    - "5.1.66.255"
    - "185.150.99.255"
```
