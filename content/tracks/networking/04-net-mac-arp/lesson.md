---
id: net-mac-arp
title: MAC addresses, Ethernet and ARP
track: networking
level: 1
minutes: 55
prerequisites: [net-ip-subnets]
skills: [mac-address, ethernet, switching, arp, ip-neigh, gratuitous-arp, ndp, tcpdump]
interview_modes: [no-ai, ai-pair]
---

## Why it matters

An IP address alone cannot deliver a frame on a LAN; the sender also needs the next device's MAC address, and ARP is how it finds it. When a VIP fails over and half the clients still hit the dead node, or a host "can ping the gateway sometimes", the answer is often a stale ARP entry. Knowing ARP also explains why "same subnet" and "different subnet" traffic behave so differently.

## Picture

![diagram](diagram.d2)

Read it top to bottom. The laptop broadcasts "who has 192.168.1.1?", the switch floods it, only the router answers, and the reply comes back as unicast. After that, the laptop sends normal frames straight to the router's MAC.

## 💡 Understand it simply

🏠 **Real-life picture.** Your LAN is one floor of an apartment building with one long corridor. Every flat has a flat number on its door, but the corridor boy who carries things between flats only goes by the name on each resident's ID badge. So before you can hand anything to "flat 1", you must know whose name is behind that door. You stand in the corridor and shout: "Who lives in flat 1? Tell flat 20!" Everyone on the floor hears it. Only the person in flat 1, Ravi, walks over to your door and quietly says: "Flat 1 is me, Ravi." You write "flat 1 = Ravi" in pencil in a small notebook by your door, so next time you do not need to shout. Letters for other buildings always go to the main-gate watchman, so for those you only ever need the watchman's name, never the name of someone in another building.

- LAN (broadcast domain) = one floor: everyone within shouting distance
- IP address = the flat number (where the thing should finally go)
- MAC address = the name on the resident's ID badge (who physically takes it at the door)
- switch = the corridor boy (remembers which door each name came out of, and walks only to that door)
- ARP request = shouting "who lives in flat 1? tell flat 20" (broadcast: everyone hears)
- ARP reply = Ravi walking to flat 20 only and saying "flat 1 is me" (unicast: one listener)
- ARP cache (`ip neigh`) = the pencil notebook by your door (old lines fade and get re-checked)
- static entry = a line written in ink (never re-checked, never fades)
- default gateway (router) = the main-gate watchman (letters for other buildings go to him)
- Ethernet frame = the outer cover with a badge name on it; IP packet = the letter inside with the flat number
- gratuitous ARP = someone shouting "flat 100 is now me, Kumar!" without anyone asking
- ARP spoofing = a stranger shouting "I am the watchman!" so everyone hands their letters to him
- router = the building wall (shouting never goes past it)

The pencil notebook has states. On Linux each line in `ip neigh` is in one of these:

```
state       plain meaning                                 what the next send does
INCOMPLETE  shouted, still waiting for an answer          packet waits; up to 3 shouts, 1 s apart
REACHABLE   answer confirmed recently (about 30 s)        send at once, no question
STALE       answer is old and not re-checked              still send at once, then start a check
DELAY       sent using a STALE answer, waiting 5 s        if TCP traffic proves it alive -> REACHABLE
PROBE       asking again, straight to the old name        3 tries; no answer -> FAILED
FAILED      nobody answered                               send fails: "Destination Host Unreachable"
PERMANENT   written in ink by hand (ip neigh add ...)     never asked, never expires
```

🎬 **What the system does, step by step**

Laptop 192.168.1.20 pings its router 192.168.1.1 for the first time. A phone 192.168.1.21 shares the switch. Short names: `:20` = 02:00:00:00:00:20 (laptop), `:01` = 02:00:00:00:00:01 (router). Switch ports: laptop p1, phone p2, router p3.

```
event                                          state after it
-----                                          --------------
start                                          laptop cache: empty    router cache: empty
                                               switch table: empty
laptop: ping -c1 192.168.1.1                   route: 192.168.1.0/24 is on this link,
                                                 so find the MAC of 192.168.1.1 itself
                                               laptop cache: 192.168.1.1 INCOMPLETE
                                                 (the ping packet waits in a queue)
 f1  :20 > ff:ff:ff:ff:ff:ff  ARP              switch: learns :20 = p1; broadcast -> floods p2, p3
     Request who-has 192.168.1.1               phone: not my IP -> ignores it, cache unchanged
     tell 192.168.1.20                         router: my IP -> router cache:
                                                 192.168.1.20 lladdr :20 STALE
 f2  :01 > :20  ARP                            switch: learns :01 = p3; :20 is known -> p1 only
     Reply 192.168.1.1 is-at :01               laptop cache: 192.168.1.1 lladdr :01 REACHABLE
 f3  :20 > :01  IPv4                           the queued ping finally leaves
     192.168.1.20 > 192.168.1.1 echo request   switch: :01 is known -> p3 only (phone sees nothing)
 f4  :01 > :20  IPv4                           router sent using its STALE entry -> DELAY
     192.168.1.1 > 192.168.1.20 echo reply     laptop prints "64 bytes from 192.168.1.1"
 +5 s  router got no proof the laptop is alive router cache: 192.168.1.20 PROBE
 f5  :01 > :20  ARP (unicast, not broadcast)   switch: p1 only
     Request who-has 192.168.1.20 tell 192.168.1.1
 f6  :20 > :01  ARP                            router cache: 192.168.1.20 lladdr :20 REACHABLE
     Reply 192.168.1.20 is-at :20
 +15 to 45 s  nothing more is sent             both entries: REACHABLE -> STALE
                                                 (kept; re-checked only when used again)
 +about 5 min  switch hears nothing from :20   switch table: the :20 line ages out
```

A second flow: a virtual IP (VIP) 10.0.0.100 moves from node1 (`:11` = 02:00:00:00:00:11) to node2 (`:12` = 02:00:00:00:00:12). Client 10.0.0.50 talks to the VIP.

```
event                                          state after it
-----                                          --------------
start                                          client cache: 10.0.0.100 lladdr :11 REACHABLE
node1 dies                                     client still sends to :11; frames reach nobody
node2 (keepalived) takes the VIP               node2: 10.0.0.100 added to its eth0
 g1  :12 > ff:ff:ff:ff:ff:ff  ARP              switch: :12 is on node2's port
     Request who-has 10.0.0.100                client already had a line for 10.0.0.100, so it
     tell 10.0.0.100  (gratuitous)               updates it: 10.0.0.100 lladdr :12 STALE
client sends its next packet                   frame goes to :12 -> node2 answers; DELAY -> REACHABLE
```

Without g1, clients keep sending to the dead `:11` until their entry fails its re-check (tens of seconds on Linux, longer on some devices), and only then shout again and find node2.

## Learn

### Words you need first

- A **link** is one piece of network where devices can hand frames to each other directly: one Ethernet segment, one Wi-Fi network, one VLAN, or one virtual cable between two containers.
- An **interface** (also called a NIC, network interface card) is a device's connection to a link. It can be real (`eth0`, `wlan0`) or virtual (`veth-l`, `docker0`).
- A **frame** is the unit sent on a link at layer 2. A **packet** is the IP unit at layer 3. The packet travels inside the frame, like a letter inside an envelope.
- A **broadcast** is a frame sent to every device on the link. A **unicast** is sent to exactly one device.

### MAC addresses

A **MAC address** (media access control address) is the hardware address of a network interface, used at layer 2. It is 48 bits, written as six hex bytes: `02:00:00:00:00:20`.

- The first 3 bytes are the **OUI** (organizationally unique identifier), assigned by the IEEE to a vendor.
- The last 3 bytes are chosen by the vendor for each card.
- Two bits in the first byte matter. The lowest bit set means **multicast/group**. The second-lowest bit set means **locally administered**, not burned in by a vendor. Docker, VMs and our labs use locally administered addresses.
- `ff:ff:ff:ff:ff:ff` is the **broadcast** MAC: every host on the link accepts it.

Worked example: decode the first byte.

```
first byte  binary      lowest bit (group?)   second bit (local?)   meaning
0x02        0000 0010   0 -> unicast          1 -> local            VM/container/lab address
0x00        0000 0000   0 -> unicast          0 -> vendor           burned in by a vendor
0x01        0000 0001   1 -> multicast        0                     e.g. 01:00:5e:... IPv4 multicast
0x33        0011 0011   1 -> multicast        1                     33:33:... IPv6 multicast
0xff        1111 1111   1                     1                     ff:ff:ff:ff:ff:ff broadcast
```

MAC addresses only matter on one link. Routers rewrite them at every hop; IP addresses stay end to end.

### Reading `ip link` line by line

```
$ ip link show eth0
2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc fq_codel state UP mode DEFAULT group default qlen 1000
    link/ether 02:00:00:00:00:20 brd ff:ff:ff:ff:ff:ff
```

- `2:` the interface index the kernel gave it. `eth0` is its name.
- `BROADCAST,MULTICAST` the link can send broadcast and multicast frames (Ethernet can).
- `UP` you switched it on (`ip link set eth0 up`). `LOWER_UP` the physical link is there: cable plugged in, Wi-Fi associated, or the other end of a veth is up.
- `mtu 1500` the biggest packet that fits in one frame on this link.
- `state UP` the overall state. `NO-CARRIER` with `state DOWN` means "switched on, but nothing on the other end".
- `link/ether 02:00:00:00:00:20` this interface's MAC address. `brd ff:ff:ff:ff:ff:ff` the broadcast MAC on this link.

The short form `ip -br link` prints one line per interface: name, state, MAC.

### Ethernet frames

An Ethernet II frame:

| Field | Size | Meaning |
|---|---|---|
| Destination MAC | 6 bytes | Who on this link should take it |
| Source MAC | 6 bytes | Who sent it |
| EtherType | 2 bytes | What is inside: 0x0800 IPv4, 0x0806 ARP, 0x86DD IPv6, 0x8100 VLAN tag |
| Payload | 46 to 1500 bytes | Usually an IP packet |
| FCS | 4 bytes | Checksum; damaged frames are dropped |

The destination comes first, so a network card can decide "is this for me?" after reading only 6 bytes. A card normally keeps frames addressed to its own MAC, to broadcast, and to multicast groups it joined, and quietly ignores the rest. Payloads shorter than 46 bytes are padded with zeros.

### How a switch learns

A switch keeps a **MAC table**: which MAC lives behind which port.

1. A frame arrives on port 3 from MAC A. The switch writes "A is on port 3".
2. It looks up the destination MAC. If known, it sends the frame out of that one port.
3. If the destination is unknown, or is broadcast, it **floods** the frame out of every port except the one it came in on.
4. Entries age out after a few minutes of silence (often 300 seconds).

Worked example with the laptop on port 1, phone on port 2 and router on port 3, starting empty:

```
frame                       learned          table after                 sent out of
laptop -> broadcast         :20 = p1         :20 p1                      p2, p3 (flood)
router -> laptop            :01 = p3         :20 p1, :01 p3              p1 only
laptop -> router            (already known)  :20 p1, :01 p3              p3 only
phone  -> broadcast         :21 = p2         :20 p1, :01 p3, :21 p2      p1, p3 (flood)
```

The switch learns only from **source** addresses. It never sends ARP itself; hosts do.

All hosts that receive each other's broadcasts form one **broadcast domain**: one LAN or one VLAN. Routers do not forward broadcasts, so they end a broadcast domain.

### ARP: from IP to MAC

The **Address Resolution Protocol** (ARP, RFC 826) answers one question on the local link: "which MAC has this IPv4 address?" An ARP message rides directly inside an Ethernet frame with EtherType 0x0806; there is no IP header. For IPv4 over Ethernet it is 28 bytes:

| ARP field | Request (f1) | Reply (f2) |
|---|---|---|
| hardware type / protocol type | 1 (Ethernet) / 0x0800 (IPv4) | same |
| address sizes | 6 (MAC) and 4 (IPv4) | same |
| opcode | 1 = request | 2 = reply |
| sender MAC | 02:00:00:00:00:20 | 02:00:00:00:00:01 |
| sender IP | 192.168.1.20 | 192.168.1.1 |
| target MAC | 00:00:00:00:00:00 (unknown yet) | 02:00:00:00:00:20 |
| target IP | 192.168.1.1 | 192.168.1.20 |

- The **request** is broadcast, because the sender does not know whom to ask.
- The **reply** is unicast, straight back to the asker.
- The target also learns the asker's mapping from the request (sender MAC + sender IP), so it does not need to ask back.

### Step by step: what the kernel does before the first frame leaves

Say the laptop runs `ping 192.168.1.1` with an empty cache.

1. **Route lookup.** The kernel finds `192.168.1.0/24 dev eth0` in its routing table: the destination is on this link, so the next hop is 192.168.1.1 itself.
2. **Neighbour lookup.** It looks for 192.168.1.1 in the neighbour table. Nothing there.
3. **Create a placeholder.** It adds `192.168.1.1 INCOMPLETE` and parks the ping packet in a small queue for that entry.
4. **Broadcast a request.** It sends the ARP request to `ff:ff:ff:ff:ff:ff`. With no answer, it repeats it, by default 3 times, about 1 second apart.
5. **Answer arrives.** The reply fills in the MAC, the entry becomes `REACHABLE`, and the queued packet is sent at once with destination MAC 02:00:00:00:00:01.
6. **No answer.** After the last try the entry becomes `FAILED`, the queued packet is dropped, and ping prints `From 192.168.1.20 icmp_seq=1 Destination Host Unreachable`. Note that the error comes from your own address: no IP packet ever left.
7. **Aging.** A `REACHABLE` entry becomes `STALE` after roughly 15 to 45 seconds without proof (the default base time is 30 s, randomized). A `STALE` entry is used straight away, then re-checked: 5 seconds in `DELAY`, then up to 3 unicast requests in `PROBE`.

What counts as "proof"? A fresh ARP reply, or the TCP layer telling the kernel that data it sent was acknowledged. Receiving a ping request does not count, which is why the router in the trace above sends a unicast probe 5 seconds after answering the ping.

### Reading tcpdump ARP lines field by field

```
$ tcpdump -eni eth0 arp
12:00:01.000000 02:00:00:00:00:20 > ff:ff:ff:ff:ff:ff, ethertype ARP (0x0806), length 42: Request who-has 192.168.1.1 tell 192.168.1.20, length 28
12:00:01.000210 02:00:00:00:00:01 > 02:00:00:00:00:20, ethertype ARP (0x0806), length 42: Reply 192.168.1.1 is-at 02:00:00:00:00:01, length 28
```

- `-e` prints the Ethernet header (the MACs), `-n` keeps addresses numeric, `-i eth0` picks the interface, `arp` is the filter.
- `12:00:01.000000` the capture time.
- `02:00:00:00:00:20 > ff:ff:ff:ff:ff:ff` source MAC > destination MAC. Broadcast on the request, the asker's MAC on the reply.
- `ethertype ARP (0x0806)` the payload is ARP.
- `length 42` the frame: 14-byte Ethernet header plus 28-byte ARP message. On a real wire the receiver often shows 60, because the sender pads short frames to the minimum size.
- `Request who-has 192.168.1.1 tell 192.168.1.20` opcode 1: target IP, then sender IP.
- `Reply 192.168.1.1 is-at 02:00:00:00:00:01` opcode 2: the answer.
- The last `length 28` is the ARP message alone.

A request whose `who-has` and `tell` addresses are the same (`who-has 10.0.0.100 tell 10.0.0.100`) is a gratuitous ARP.

### The neighbour table

Answers go into the **ARP cache**, called the neighbour table on Linux:

```
$ ip neigh
192.168.1.1 dev wlan0 lladdr 02:00:00:00:00:01 REACHABLE
192.168.1.21 dev wlan0 lladdr 02:00:00:00:00:21 STALE
192.168.1.50 dev wlan0 FAILED
```

Read each line left to right: the IP address, `dev` the interface it was learned on, `lladdr` the link-layer (MAC) address, and the state. A `FAILED` line has no `lladdr` because nobody answered. Line 2 is not a problem: `STALE` just means "not confirmed lately"; the entry still works.

Useful commands:

```
ip neigh show 192.168.1.1                                             one entry
ip neigh flush all                                                    empty the dynamic entries
ip neigh add 192.168.1.50 lladdr 02:00:00:00:00:50 dev eth0 nud permanent   static entry
ip neigh replace 192.168.1.1 lladdr 02:00:00:00:00:01 dev eth0 nud permanent  add or overwrite
```

`nud` stands for neighbour unreachability detection, the state machine described above. `arp -n` (from the older net-tools package) prints the same table.

### ARP only works inside the subnet

Before sending, the host compares the destination with its own subnet (from the previous lesson):

- **Same subnet** (192.168.1.20 to 192.168.1.21): ARP for 192.168.1.21 directly.
- **Different subnet** (192.168.1.20 to 203.0.113.10): look up the route, find the gateway 192.168.1.1, and **ARP for the gateway**, not for the server. The frame goes to the router's MAC; the IP packet inside still says 203.0.113.10.
- **Different subnet and no route**: nothing is sent at all. You get `Network is unreachable` at once.

You can ask the kernel which neighbour it will need:

```
$ ip route get 203.0.113.10
203.0.113.10 via 192.168.1.1 dev wlan0 src 192.168.1.20 uid 1000
```

`via 192.168.1.1` is the neighbour to ARP for. If the output had no `via`, the destination would be on the link and the kernel would ARP for it directly.

### Gratuitous ARP

A **gratuitous ARP** is an ARP that a host sends about its own IP without being asked, broadcast to the whole LAN. Uses:

- **Failover of a virtual IP (VIP).** With keepalived (VRRP), when the backup node takes over the VIP, it sends gratuitous ARP so switches and hosts update their tables to the new MAC at once, instead of waiting for old entries to expire. Linux updates an entry it already has; by default it does not create new entries from an unasked announcement.
- Announcing a new address and spotting duplicates when an interface comes up.

You can send one by hand with `arping -c 3 -U -I eth0 10.0.0.100` (package iputils-arping), where `-U` means unsolicited.

Cloud note: AWS VPCs do not support broadcast, so classic gratuitous-ARP failover does not work there. You move a secondary private IP or an Elastic IP through the API instead.

### ARP spoofing in one paragraph

ARP has no authentication. Any host on the LAN can send a reply saying "192.168.1.1 is at my MAC", and victims will send their gateway traffic to the attacker, who can read or change it (a man-in-the-middle attack). Defences: Dynamic ARP Inspection and port security on managed switches, static entries for critical hosts, separate VLANs, and above all encryption (TLS, SSH, VPN) so intercepted traffic is useless.

### IPv6 uses NDP, not ARP

IPv6 replaces ARP with the **Neighbor Discovery Protocol** (NDP, RFC 4861). It uses ICMPv6 Neighbor Solicitation and Neighbor Advertisement messages sent to multicast, not broadcast. Same idea, same states, same table: `ip -6 neigh`.

### Troubleshooting this layer

| Symptom | Command | What you see | Meaning |
|---|---|---|---|
| `ping 192.168.1.1` prints `Destination Host Unreachable` from your own IP | `ip neigh show 192.168.1.1` | `192.168.1.1 dev eth0 FAILED` (or `INCOMPLETE` while it is still trying) | Nobody answered ARP. Wrong IP, wrong VLAN, unplugged cable, or the gateway is down. |
| Same, and you want proof | `tcpdump -eni eth0 arp` | `Request who-has 192.168.1.1` repeating, never a `Reply` | Your requests leave; no answer comes back. Look at the other host or the switch port and VLAN. |
| Nothing works at all on one interface | `ip link show eth0` | `NO-CARRIER` and `state DOWN` | No physical link. Cable, port or Wi-Fi first; ARP cannot help. |
| The network "drops every few minutes" | `ip neigh show 192.168.1.1` a few times, plus `tcpdump -eni eth0 arp` | The `lladdr` changes; two MACs answer for one IP | Duplicate IP or ARP spoofing. The OUI of the odd MAC hints at the device. |
| After a VIP failover, some clients still hit the dead node | `ip neigh show 10.0.0.100` on a client | Still the old node's MAC | The gratuitous ARP was not sent or not received. `ip neigh flush 10.0.0.100` on the client, then fix the failover. |
| Off-subnet traffic fails, local traffic works | `ip route get 203.0.113.10`, then `ip neigh show <gateway>` | No `via`, or the gateway entry is `FAILED` | Missing default route, or the gateway does not answer ARP. |

### Common mistakes

- Expecting to see the remote server's MAC in your ARP cache. You only ever see MACs on your own link.
- Thinking the ARP reply is broadcast. The request is; the reply is unicast.
- Treating `STALE` as broken. It is a normal, usable state.
- Blaming DNS or the app when `ip neigh` shows the gateway as `FAILED`.

## Do it

Open the lab for this lesson. You will build a two-host LAN with network namespaces and a veth pair, give both ends fixed MAC addresses, capture the ARP request and reply with tcpdump, read the neighbour table, add a static entry and see that no ARP is sent for it, and then watch what happens when you ping an address in another subnet, first with no route and then via a gateway.

## Check yourself

Take the quiz. It includes reading tcpdump ARP lines and a failover scenario.

## Interview angle

- Explain ARP step by step, including which messages are broadcast and which are unicast.
- "You ping a server in another subnet. Whose MAC is in the frame?" (the gateway's).
- How a switch learns MACs and what flooding is.
- Gratuitous ARP and VIP failover (keepalived), and why it does not work the same way in a cloud VPC.
- ARP spoofing and how to defend against it; NDP for IPv6.

No-AI rounds: draw the ARP exchange and a switch's MAC table filling up. AI-pair rounds: you may use an assistant, but you are graded on catching errors such as "the ARP reply is broadcast" or "ARP finds the MAC of a server on the internet".
