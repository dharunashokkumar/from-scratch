---
id: net-ip-subnets
title: IP addresses and subnets
track: networking
level: 1
minutes: 65
prerequisites: [net-layers]
skills: [ipv4, cidr, subnetting, subnet-mask, private-ranges, ipv6-basics, vpc-cidr, ipcalc]
interview_modes: [no-ai, ai-pair]
---

## Why it matters

Every cloud VPC, Kubernetes cluster and Docker network starts with a CIDR block, and picking it wrong is painful to undo: overlapping ranges break VPN and peering, and a subnet that is too small runs out of IPs during a scale-up. Subnet math is also the most common written drill in campus networking rounds. You need to do it by hand, fast.

## Picture

![diagram](diagram.d2)

A /16 VPC split into /24 subnets, with the 5 addresses AWS keeps in each one. Leave free space for later.

![bits](diagram-bits.d2)

The same idea at bit level: a /26 prefix means the first 26 bits name the network and the last 6 bits number the hosts.

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a big housing township. Every home has one long number. The first part of the number says which building it is in; the rest says which flat inside that building. The township office decides how many digits belong to the building and how many to the flat: a building with more flat digits holds more flats. Inside one building you walk straight to your friend's door. For any other building you give the parcel to the watchman at your gate, and he takes it on.

- IP address = the home's full number (32 bits, written as four numbers like 192.168.1.70)
- network part = the building number
- host part = the flat number inside the building
- prefix `/26` = "the first 26 bits are the building number, the last 6 are the flat"
- subnet mask `255.255.255.192` = a stencil card with holes only over the building digits
- AND (address with mask) = laying the stencil on the number: only the building number shows through
- network address = the building's name board (flat 0; nobody lives there)
- broadcast address = the building's loudspeaker (the last number; it reaches every flat)
- usable hosts = the real flats people can live in (all numbers minus those two)
- block size = how many numbers each building takes (64 for /26)
- default gateway = the watchman at the building gate (takes anything for other buildings)
- private ranges (10.x, 172.16-31.x, 192.168.x) = numbering used only inside townships; outside, the township office (NAT) puts its own public address on the parcel

The common sizes:

```
prefix  mask              block (in which octet)  addresses   usable     typical use
------  ----              ----------------------  ---------   ------     -----------
/16     255.255.0.0       1 in octet 2            65,536      65,534     a whole VPC
/20     255.255.240.0     16 in octet 3           4,096       4,094      a big subnet
/24     255.255.255.0     1 in octet 3            256         254        home LAN, common subnet
/25     255.255.255.128   128 in octet 4          128         126        half a /24
/26     255.255.255.192   64 in octet 4           64          62         small office or team
/27     255.255.255.224   32 in octet 4           32          30         small subnet
/28     255.255.255.240   16 in octet 4           16          14         smallest AWS subnet
/29     255.255.255.248   8 in octet 4            8           6          a few servers
/30     255.255.255.252   4 in octet 4            4           2          router-to-router link
/31     255.255.255.254   2 in octet 4            2           2          point-to-point (RFC 3021)
/32     255.255.255.255   1                       1           1          one single host
```

🎬 **What the system does, step by step**

Trace 1: subnet math for 192.168.1.70/26, bit by bit.

```
step                                    value after it
----                                    --------------
write the address in binary             11000000.10101000.00000001.01000110
                                        (70 = 64 + 4 + 2 -> 01000110)
/26 -> 26 ones, then 6 zeros            11111111.11111111.11111111.11000000 = 255.255.255.192
AND octet 1: 11000000 AND 11111111      11000000 = 192 (a 255 in the mask keeps the octet as is)
AND octet 2: 10101000 AND 11111111      10101000 = 168
AND octet 3: 00000001 AND 11111111      00000001 = 1
AND octet 4, one bit at a time (rule: 1 AND 1 = 1, anything else = 0)
   bit 128:  0 AND 1 = 0
   bit  64:  1 AND 1 = 1                kept: the mask bit is 1
   bit  32:  0 AND 0 = 0                from here the mask bits are 0, so every result is 0
   bit  16:  0 AND 0 = 0
   bit   8:  0 AND 0 = 0
   bit   4:  1 AND 0 = 0                the address had a 1 here; the mask wipes it
   bit   2:  1 AND 0 = 0                wiped too
   bit   1:  0 AND 0 = 0
   result                               01000000 = 64
network address                         192.168.1.64
broadcast: set the 6 host bits to 1     01111111 = 127 -> 192.168.1.127
usable hosts                            192.168.1.65 to 192.168.1.126 = 2^6 - 2 = 62
same answer by block size
   block = 256 - 192                    64
   block 1: 0 to 63                     is 70 <= 63? no, move on
   block 2: 64 to 127                   is 70 <= 127? yes -> stop: network .64, broadcast .127
```

Trace 2: the laptop 192.168.1.20/26 (gateway 192.168.1.1) decides where each packet goes.

```
event                                    state after it
-----                                    --------------
address set: 192.168.1.20/26             my network: 20 = 00010100, AND 11000000 = 00000000
                                           -> 192.168.1.0/26 (covers .0 to .63)
kernel adds routes by itself             192.168.1.0/26 dev eth0 proto kernel scope link src 192.168.1.20
DHCP adds the gateway                    default via 192.168.1.1 dev eth0  (.1 is inside .0-.63: allowed)
send to 192.168.1.50
   50 = 00110010 AND 11000000            00000000 -> 192.168.1.0 = my network -> SAME SUBNET
   deliver directly                      ARP "who has 192.168.1.50?", frame goes to that host's MAC
send to 192.168.1.70
   70 = 01000110 AND 11000000            01000000 -> 192.168.1.64, not 192.168.1.0 -> OTHER SUBNET
   use the gateway                       ARP for 192.168.1.1; frame to the router's MAC;
                                           IP destination stays 192.168.1.70
send to 203.0.113.10
   AND 255.255.255.192                   203.0.113.0, not 192.168.1.0 -> OTHER NETWORK -> gateway
check with the kernel                    $ ip route get 192.168.1.70
                                         192.168.1.70 via 192.168.1.1 dev eth0 src 192.168.1.20
```

What if: type the mask as /16 by mistake. The laptop now thinks all of 192.168.0.0 to 192.168.255.255 is local, so for 192.168.200.5 it never uses the gateway. It asks "who has 192.168.200.5?" on the LAN, nobody answers, `ip neigh` shows the address as INCOMPLETE, and ping gets no replies.

## Learn

### An IPv4 address is 32 bits

An **IPv4 address** is a 32-bit number. A **bit** is a single 0 or 1. We write the 32 bits as four **octets** (groups of 8 bits), each shown in decimal from 0 to 255, separated by dots: `192.168.1.20`.

Bit values in one octet, left to right: **128 64 32 16 8 4 2 1**. They add up to 255.

Decimal to binary, step by step (the subtract method), for 77:

1. Is 77 >= 128? No: write 0.
2. Is 77 >= 64? Yes: write 1, 77 - 64 = 13 left.
3. 13 >= 32? No: 0. 13 >= 16? No: 0.
4. 13 >= 8? Yes: 1, 5 left. 5 >= 4? Yes: 1, 1 left. 1 >= 2? No: 0. 1 >= 1? Yes: 1.
5. Result: `01001101`. Check: 64 + 8 + 4 + 1 = 77.

More: `192 = 128+64 = 11000000`, `168 = 128+32+8 = 10101000`, `20 = 16+4 = 00010100`, `200 = 128+64+8 = 11001000`.

### Network part and host part

Every address is split into a **network part** (which network, the "building") and a **host part** (which machine on it, the "flat"). A **subnet** is one such network: a block of addresses that share the same network part.

The **prefix length**, written after a slash in **CIDR** notation (Classless Inter-Domain Routing), says how many leading bits are the network: `/24` means 24 network bits and 32 - 24 = 8 host bits. The **subnet mask** says the same thing in address form: ones for network bits, zeros for host bits. `/24` is `255.255.255.0`.

Building a mask from a prefix, step by step, for /20:

1. 20 bits = 8 + 8 + 4. So two full octets of ones, then 4 ones in the third octet.
2. Full octets are 255. Four ones then four zeros: `11110000` = 128+64+32+16 = 240.
3. The rest is 0. Mask = `255.255.240.0`.

The only values a mask octet can take:

| Ones in the octet | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
|---|---|---|---|---|---|---|---|---|---|
| Octet value | 0 | 128 | 192 | 224 | 240 | 248 | 252 | 254 | 255 |

`ipcalc` also prints a **wildcard**: the mask flipped (zeros become ones). For /26 it is `0.0.0.63`. Some router access lists use it; it is the same information.

In each subnet:

- **Network address**: all host bits 0. Names the subnet; not given to a host.
- **Broadcast address**: all host bits 1. Means "everyone on this subnet".
- **Usable hosts**: 2^(host bits) - 2.

Special cases: a **/31** has 2 addresses and both are usable on point-to-point links (RFC 3021). A **/32** is one single address, used for host routes and loopback IPs.

### Method 1: AND the address with the mask

**AND** is a bit rule: 1 AND 1 = 1, every other pair gives 0. ANDing an address with its mask keeps the network bits and wipes the host bits, which is exactly the network address. Computers do it this way.

1. Write the address and the mask in binary, one octet under the other.
2. Where the mask octet is 255, copy the address octet. Where it is 0, write 0.
3. In the one remaining octet, AND bit by bit.
4. That gives the network address. For the broadcast, turn every host bit into 1.

Example: 10.1.2.77/26. Mask octet 4 is 192 = `11000000`. 77 = `01001101`. AND = `01000000` = 64. Network 10.1.2.64. Host bits all 1: `01111111` = 127. Broadcast 10.1.2.127.

### Method 2: the block size trick (fast, on paper)

1. Find the **interesting octet**: the one where the mask is not 255 and not 0.
2. **Block size** = 256 - mask value in that octet.
3. Network = the largest multiple of the block size that is less than or equal to the address's octet. Later octets become 0.
4. Broadcast = network + block size - 1 in that octet. Later octets become 255.
5. Usable range = network + 1 to broadcast - 1.

If the prefix is a multiple of 8 (/8, /16, /24), there is no interesting octet: the network ends exactly at an octet boundary.

### Same subnet, or send to the gateway?

Every host makes this choice for every packet it sends:

1. Take the destination address and AND it with **my own** mask.
2. Compare the result with **my own** network address.
3. Equal: the destination is on my link. Find its MAC with ARP and send the frame straight to it.
4. Different: send the frame to my **default gateway** (the router), whose MAC I find with ARP. The IP destination does not change.

Linux does this through its routing table: the line `192.168.1.0/26 dev eth0 ... scope link` (added by the kernel when you set the address) matches local destinations, and `default via 192.168.1.1` catches the rest. The gateway itself must be inside one of your subnets, or the kernel refuses to use it.

### Worked drills

1. **192.168.1.20/24.** Mask ends at the octet boundary. Network 192.168.1.0, broadcast 192.168.1.255, 254 hosts.
2. **10.1.2.77/26.** Mask 255.255.255.192, block 256 - 192 = 64. Multiples: 0, 64, 128. 77 falls in 64. Network 10.1.2.64, broadcast 10.1.2.127, hosts .65 to .126 (62).
3. **172.16.45.200/20.** Mask 255.255.240.0, interesting octet is the third, block 16. Multiples: 32, 48. 45 falls in 32. Network 172.16.32.0, broadcast 172.16.47.255, 4094 hosts.
4. **Same subnet?** 192.168.1.20/28 and 192.168.1.30/28: block 16, both in 16 to 31, so yes. 192.168.1.20/28 and 192.168.1.40/28: 40 is in 32 to 47, so no; they need a router.
5. **10.0.0.9/30.** Block 4. Network 10.0.0.8, broadcast 10.0.0.11, usable .9 and .10. Classic router-to-router link.
6. **Split 10.0.0.0/16 into 4.** 4 = 2^2, so borrow 2 bits: /18, block 64 in the third octet. 10.0.0.0/18, 10.0.64.0/18, 10.0.128.0/18, 10.0.192.0/18.
7. **Smallest subnet for 50 hosts.** 2^6 - 2 = 62 is the first that fits, so /26. In AWS you get 64 - 5 = 59 usable, still enough.

### Drill table (cover the answers and practise)

"Block" is the block size and the octet it steps in. Every row was checked with Python's `ipaddress` module.

| Address | Mask | Block | Network | Broadcast | Usable range | Hosts |
|---|---|---|---|---|---|---|
| 192.168.1.20/24 | 255.255.255.0 | 1 (3rd) | 192.168.1.0 | 192.168.1.255 | .1 - .254 | 254 |
| 192.168.1.20/26 | 255.255.255.192 | 64 (4th) | 192.168.1.0 | 192.168.1.63 | .1 - .62 | 62 |
| 192.168.1.70/26 | 255.255.255.192 | 64 (4th) | 192.168.1.64 | 192.168.1.127 | .65 - .126 | 62 |
| 10.20.30.40/27 | 255.255.255.224 | 32 (4th) | 10.20.30.32 | 10.20.30.63 | .33 - .62 | 30 |
| 198.51.100.33/27 | 255.255.255.224 | 32 (4th) | 198.51.100.32 | 198.51.100.63 | .33 - .62 | 30 |
| 192.168.10.200/28 | 255.255.255.240 | 16 (4th) | 192.168.10.192 | 192.168.10.207 | .193 - .206 | 14 |
| 10.255.3.200/29 | 255.255.255.248 | 8 (4th) | 10.255.3.200 | 10.255.3.207 | .201 - .206 | 6 |
| 192.168.1.250/30 | 255.255.255.252 | 4 (4th) | 192.168.1.248 | 192.168.1.251 | .249 - .250 | 2 |
| 10.0.0.9/30 | 255.255.255.252 | 4 (4th) | 10.0.0.8 | 10.0.0.11 | .9 - .10 | 2 |
| 10.50.100.1/22 | 255.255.252.0 | 4 (3rd) | 10.50.100.0 | 10.50.103.255 | 10.50.100.1 - 10.50.103.254 | 1,022 |
| 10.10.10.10/21 | 255.255.248.0 | 8 (3rd) | 10.10.8.0 | 10.10.15.255 | 10.10.8.1 - 10.10.15.254 | 2,046 |
| 172.16.45.200/20 | 255.255.240.0 | 16 (3rd) | 172.16.32.0 | 172.16.47.255 | 172.16.32.1 - 172.16.47.254 | 4,094 |
| 172.16.100.5/19 | 255.255.224.0 | 32 (3rd) | 172.16.96.0 | 172.16.127.255 | 172.16.96.1 - 172.16.127.254 | 8,190 |
| 172.20.4.15/12 | 255.240.0.0 | 16 (2nd) | 172.16.0.0 | 172.31.255.255 | 172.16.0.1 - 172.31.255.254 | 1,048,574 |
| 10.200.15.6/12 | 255.240.0.0 | 16 (2nd) | 10.192.0.0 | 10.207.255.255 | 10.192.0.1 - 10.207.255.254 | 1,048,574 |
| 100.70.3.4/10 | 255.192.0.0 | 64 (2nd) | 100.64.0.0 | 100.127.255.255 | 100.64.0.1 - 100.127.255.254 | 4,194,302 |

Two traps in the table. In row 7, 10.255.3.200/29 is the network address itself, so you cannot give it to a host. And with bigger subnets an address ending in .0 or .255 can be a normal host: 10.50.101.0/22 is a valid host address, because its network is 10.50.100.0.

### How big a subnet do you need?

How many hosts do you need, and which prefix fits (classic count, minus 2)?

| Hosts needed | 2 | 6 | 14 | 30 | 62 | 126 | 254 | 1,022 | 2,046 |
|---|---|---|---|---|---|---|---|---|---|
| Smallest prefix | /30 | /29 | /28 | /27 | /26 | /25 | /24 | /22 | /21 |

One more host than the number shown (15, 31, 63...) pushes you to the next bigger block.

### Splitting unevenly (VLSM) and summarising

**VLSM** (variable-length subnet masks) means cutting one block into subnets of different sizes. Always place the biggest first, so each subnet starts on a multiple of its own block size.

Split 192.168.10.0/24 for Sales (100 hosts), Dev (50), Ops (20) and one router link (2):

1. Sales needs 100: /25 (126). Take 192.168.10.0/25 (.0 to .127).
2. Dev needs 50: /26 (62). Next free start is .128: 192.168.10.128/26 (.128 to .191).
3. Ops needs 20: /27 (30). Next is .192: 192.168.10.192/27 (.192 to .223).
4. Link needs 2: /30. Next is .224: 192.168.10.224/30 (.224 to .227).
5. Left free: .228 to .255, which is 192.168.10.228/30, 192.168.10.232/29 and 192.168.10.240/28.

**Summarising** goes the other way: several neighbouring networks written as one bigger prefix, so a router needs one line instead of four. 10.0.0.0/24, 10.0.1.0/24, 10.0.2.0/24 and 10.0.3.0/24 differ only in the last 2 bits of the third octet (0 to 3 is `000000xx`), so they share the first 22 bits: **10.0.0.0/22**.

### Read the tools' output, line by line

```
$ ipcalc 10.1.2.77/26
Address:   10.1.2.77            00001010.00000001.00000010.01 001101
Netmask:   255.255.255.192 = 26 11111111.11111111.11111111.11 000000
Wildcard:  0.0.0.63             00000000.00000000.00000000.00 111111
=>
Network:   10.1.2.64/26         00001010.00000001.00000010.01 000000
HostMin:   10.1.2.65            00001010.00000001.00000010.01 000001
HostMax:   10.1.2.126           00001010.00000001.00000010.01 111110
Broadcast: 10.1.2.127           00001010.00000001.00000010.01 111111
Hosts/Net: 62                    Class A, Private Internet
```

- The space inside the binary column is the split between network bits (left) and host bits (right). 26 bits on the left, 6 on the right.
- `Address` is your input; `Netmask` is the mask and its prefix.
- `Network` is the AND result: host bits all 0.
- `HostMin` and `HostMax` are the first and last usable addresses: host bits `000001` and `111110`.
- `Broadcast` has host bits all 1.
- `Hosts/Net: 62` is 2^6 - 2. "Class A, Private Internet" is the old class name and a note that 10.x is private.

```
$ ip -br addr show eth0
eth0             UP             192.168.1.20/26
$ ip route
default via 192.168.1.1 dev eth0
192.168.1.0/26 dev eth0 proto kernel scope link src 192.168.1.20
```

The kernel did the AND for you: from the address 192.168.1.20/26 it computed the network 192.168.1.0/26 and added that **connected route** (`proto kernel`) without being asked.

```
$ ip route get 192.168.1.50
192.168.1.50 dev eth0 src 192.168.1.20 uid 1000
    cache
$ ip route get 192.168.1.70
192.168.1.70 via 192.168.1.1 dev eth0 src 192.168.1.20 uid 1000
    cache
```

`ip route get` asks "how would you send to this address?" without sending anything. No `via` means same subnet, delivered directly. `via 192.168.1.1` means through the gateway. `src` is the source address it would use; `uid` is the user who asked.

A Python check, handy in scripts and interviews:

```
$ python3 -c "import ipaddress as i; n=i.ip_interface('10.1.2.77/26').network; print(n, n.broadcast_address)"
10.1.2.64/26 10.1.2.127
```

### Special ranges you must recognise

| Range | Meaning |
|---|---|
| 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16 | Private (RFC 1918). Not routed on the internet; reach out via NAT. |
| 127.0.0.0/8 | Loopback. 127.0.0.1 is "this machine". |
| 169.254.0.0/16 | Link-local. Self-assigned when DHCP fails; clouds also use 169.254.169.254 for instance metadata. |
| 100.64.0.0/10 | Carrier-grade NAT (RFC 6598). If your router's WAN IP is here, your ISP is NATing you. |
| 0.0.0.0 | "Any address" when a server binds; "no address" as a source. |
| 192.0.2.0/24, 198.51.100.0/24, 203.0.113.0/24 | Reserved for documentation (RFC 5737). |

Note 172.16.0.0/12 covers 172.16.0.0 to 172.31.255.255, not just 172.16.x.x. **NAT** (network address translation) is the router swapping a private source address for its public one; lesson 6 covers it. **DHCP** is the protocol that hands a host its address, mask and gateway automatically.

Older textbooks and many campus interviews still ask **classes**: A (first octet 1-126, default /8), B (128-191, /16), C (192-223, /24). Classes have been obsolete since CIDR; say so, then answer.

### IPv6 in two minutes

- 128 bits, written as eight groups of 4 hex digits: `2001:db8:0:0:0:0:0:1`. Leading zeros in a group can be dropped, and one run of zero groups can become `::`, giving `2001:db8::1`. (2001:db8::/32 is the documentation range.)
- `::1` is loopback. `fe80::/10` is link-local; every IPv6 interface has one.
- A normal subnet is a **/64**: 64 bits of network, 64 bits for hosts. SLAAC (automatic address setup) needs /64.
- There are enough addresses that every device can have a public one, so NAT is not needed. You still need a firewall.
- No broadcast in IPv6; multicast replaces it.

### CIDR in the cloud

- A VPC gets one block, often a /16 such as 10.0.0.0/16. AWS allows VPC blocks from /16 to /28.
- You carve it into subnets, usually one public and one private per availability zone.
- AWS reserves 5 addresses per subnet: the first four and the last. A /24 gives 251 usable; a /28 gives 11.
- Plan for growth and peering: two VPCs with overlapping CIDRs cannot be peered. Do not give every environment 10.0.0.0/16.

### Troubleshooting this layer

| Symptom | Command | What you would see | What it means |
|---|---|---|---|
| Laptop reaches nothing, odd address | `ip -br addr` | `169.254.37.12/16` | DHCP failed; the host gave itself a link-local address |
| Some "remote" hosts never answer | `ip -br addr`, then `ip neigh` | mask wider than it should be (for example /16); target `INCOMPLETE` | Host thinks the target is local and ARPs for it instead of using the gateway |
| Some neighbours go through the router | `ip route get <neighbour>` | `via 192.168.1.1` for a host on the same LAN | Mask narrower than the rest of the LAN |
| Cannot add the default route | `ip route add default via 10.0.0.1` | `Error: Nexthop has invalid gateway.` | The gateway is not inside any of your subnets |
| VPN or peering sends traffic the wrong way | `ip route get 10.0.0.5` | `dev tun0` where you expected `dev eth0`, or the reverse | Two networks use overlapping CIDRs |
| New servers fail to launch | cloud console or API error | subnet has no free addresses | Subnet too small; remember the 5 AWS reserves |

### Common mistakes

- Treating 172.20.0.0 as public. It is inside 172.16.0.0/12.
- Forgetting the -2 (or the -5 in AWS).
- Assigning the network or broadcast address to a host.
- Using a CIDR whose base is not the network address, such as 10.0.1.5/24 in a config that expects 10.0.1.0/24.
- Comparing the destination with the wrong mask: always use your own mask for the same-subnet test.
- Off-by-one on the broadcast: it is network + block - 1, not network + block.

## Do it

Open the lab for this lesson. You will solve subnet drills by hand and write each answer to a file, write a small Python helper that computes network and broadcast for any CIDR, and then give an address to a software interface and watch the kernel add the connected route by itself.

## Check yourself

The quiz is mostly drills. Use the block size trick on paper first, then check with ipcalc if you get stuck.

## Interview angle

- Live drills: network, broadcast, usable range and count for a given CIDR, under time pressure, without a calculator.
- "Are these two hosts in the same subnet?" and what happens if they are not (they need a router).
- Design a VPC: pick the CIDR, split per AZ into public and private, leave space, avoid overlap with the office VPN.
- Private ranges, CGNAT, link-local and loopback by sight.
- IPv6 basics: size, /64, link-local, why no NAT.

No-AI rounds: subnet on a whiteboard and explain the bits. AI-pair rounds: you may use an assistant, but expect it to make an off-by-one in a broadcast address or call 172.20.x.x public; you are graded on catching and fixing that.
