== linux
linux-what-is-os | What an OS, kernel and shell are
linux-terminal-basics | "Terminal basics: commands, options and help"
linux-filesystem-tree | The filesystem tree and paths
linux-files-dirs | "Files and directories: create, copy, move, delete, find"
linux-view-edit | Viewing and editing files
linux-permissions | File permissions and ownership
linux-users-groups | Users, groups and sudo
linux-pipes-redirection | Pipes, redirection and exit codes
linux-text-tools | "Text tools: grep, cut, sort, uniq, sed, awk"
linux-processes-signals | Processes and signals
linux-packages | "Installing software: apt and dpkg"
linux-env-scripting | Environment variables and shell scripting
linux-systemd | systemd services
linux-logs | Logs and journalctl
linux-scheduling | "Scheduling: cron and systemd timers"
linux-networking-cmds | Networking from the command line
linux-disks-mounts | Disks, filesystems and mounts
linux-ssh | SSH and keys
linux-troubleshooting | Troubleshooting a slow or broken server
linux-incident-drill | "Capstone: incident drill"
== dsa
dsa-memory | How programs use memory
dsa-big-o | "Big-O: how fast is fast enough"
dsa-arrays | Arrays and vectors
dsa-strings | Strings
dsa-two-pointers | Two pointers
dsa-sliding-window | Sliding window
dsa-hashing | Hashing and unordered_map
dsa-recursion | Recursion and backtracking
dsa-sorting | Sorting
dsa-binary-search | Binary search
dsa-linked-lists | "Linked lists: build one yourself"
dsa-linked-list-patterns | "Linked list patterns: reverse, middle, cycle, merge"
dsa-stacks | "Stacks"
dsa-queues | "Queues and deques"
dsa-trees | Binary trees and traversals
dsa-bst | Binary search trees
dsa-heaps | Heaps and priority queues
dsa-graphs | "Graphs: BFS and DFS"
dsa-shortest-paths | Shortest paths
dsa-dp-basics | Dynamic programming basics
dsa-patterns | Patterns cheat sheet and timed OA
dsa-bug-squash | "Bug squash: debug an existing C++ codebase"
dsa-machine-coding | "Machine coding: LRU cache and rate limiter"
== networking
net-basics | What a network is
net-layers | Network layers (OSI and TCP/IP)
net-ip-subnets | IP addresses and subnets
net-mac-arp | MAC addresses, Ethernet and ARP
net-routing | Routing and the default gateway
net-nat | NAT, masquerade and port forwarding
net-tcp-udp | TCP vs UDP
net-ports-sockets | Ports and sockets
net-tcp-handshake | TCP handshake and teardown
net-dns | DNS end to end
net-http1 | HTTP/1.1 from the wire up
net-http2-http3 | HTTP/2 and HTTP/3
net-tls | "TLS: encryption, certificates and the chain of trust"
net-load-balancers | Load balancers and reverse proxies
net-cdn | CDNs and HTTP caching
net-firewalls | Firewalls, iptables and nftables
net-url-journey | What happens when you type a URL and press Enter
net-incident-drill | Network incident drill
== os
os-what-is-os | What an operating system is and does
os-kernel-syscalls | Kernel mode, user mode and system calls
os-boot | How a computer boots
os-processes-pcb | Processes and the Process Control Block
os-process-states | Process states, zombies and orphans
os-fork-exec-wait | fork, exec and wait
os-threads | Threads
os-cpu-scheduling | CPU scheduling (FCFS, SJF, SRTF, priority, Round Robin)
os-context-switch | Context switching
os-synchronization | Synchronization (race conditions, locks, semaphores, monitors)
os-classic-sync-problems | "Classic synchronization problems: producer-consumer, readers-writers, dining philosophers"
os-deadlocks | "Deadlocks: Coffman conditions, resource allocation graphs, Banker's algorithm"
os-memory-basics | Memory basics, address binding and contiguous allocation
os-paging | Paging, page tables and the TLB
os-virtual-memory | Virtual memory, demand paging and page faults
os-page-replacement | Page replacement algorithms (FIFO, OPT, LRU, Clock)
os-segmentation-fragmentation | Segmentation, fragmentation, buddy and slab allocators
os-file-systems | File systems, inodes and links
os-io-interrupts | I/O, interrupts, DMA and disk scheduling
os-containers-namespaces | Containers from the OS view, namespaces and cgroups
== dbms
dbms-what-is-database | What is a database (and a DBMS)?
dbms-tables-types | Tables, data types and constraints
dbms-keys-relationships | Keys and relationships
dbms-select-basics | SELECT basics - filtering, sorting and NULL
dbms-insert-update-delete | Changing data - INSERT, UPDATE, DELETE and upsert
dbms-joins | Joins - combining tables
dbms-aggregation | Aggregation - COUNT, SUM, GROUP BY and HAVING
dbms-subqueries-ctes | Subqueries and CTEs - queries inside queries
dbms-window-functions | Window functions - ranks, running totals and top-N per group
dbms-indexes | Indexes - finding rows without reading the whole table
dbms-normalization | Normalization - one fact in one place
dbms-transactions-acid | Transactions and ACID - all or nothing
dbms-isolation-levels | Isolation levels - when two transactions meet
dbms-locking-mvcc | Locking and MVCC - how many people share one table
dbms-query-plans | Query plans - reading EXPLAIN like a map
dbms-postgres-admin | PostgreSQL administration - processes, config, roles, connections
dbms-backup-replication | Backups, point-in-time recovery and replication
dbms-nosql-vs-sql | NoSQL vs SQL - picking the right store
dbms-slow-query-fix | Fix a slow query - the debugging method (break-fix)
dbms-deadlock-fix | Fix a deadlock - money transfers that fail at random (break-fix)
dbms-interview-drill | The SQL interview round - classic problems, step by step
== docker
docker-why-containers | Why containers? Images, containers and the Docker engine
docker-vms-vs-containers | Virtual machines vs containers
docker-first-container | Running containers - the lifecycle from create to rm
docker-namespaces-cgroups | Under the hood - namespaces and cgroups
docker-images-layers | Images and layers - union filesystem, copy-on-write, tags and digests
docker-dockerfile-basics | Writing your first Dockerfile
docker-build-cache | The build cache and .dockerignore
docker-cmd-entrypoint-signals | CMD, ENTRYPOINT, PID 1 and stopping cleanly
docker-multi-stage | Multi-stage builds and small images
docker-volumes | Volumes, bind mounts and tmpfs
docker-port-publishing | Publishing ports
docker-networking | Docker networking - bridges, DNS by name and isolation
docker-compose | Docker Compose - many containers from one file
docker-registries | Registries, tags and digests - shipping images
docker-image-security | Image security - non-root, small bases, no secrets in layers
docker-logs-debugging | Logs, exit codes and debugging crashed containers
docker-resource-limits | Resource limits, OOM kills and restart policies
docker-healthchecks | Health checks, depends_on and liveness vs readiness
docker-break-fix | "Break-fix drill: debug a broken Compose stack"
docker-interview-drill | "Docker interview drill: questions, model answers and a timed fix"
== system-design
sd-rounds-framework | What a system design round tests, and a 45-minute plan
sd-estimation | Back-of-envelope estimation
sd-latency-numbers | Latency numbers every engineer should know
sd-scaling | Scaling up and scaling out
sd-load-balancing | Load balancing
sd-caching | Caching
sd-databases-at-scale | "Databases at scale: replication and sharding"
sd-consistency-cap | Consistency, CAP and quorums
sd-queues-async | Queues and async processing
sd-rate-limiting | Rate limiting
sd-api-design | API design
sd-storage-cdn | Object storage, uploads and CDNs
sd-observability | "Observability: metrics, logs and traces"
sd-reliability | "Reliability: SLOs, timeouts, retries and circuit breakers"
sd-design-url-shortener | "Design a URL shortener"
sd-design-rate-limiter | "Design a distributed rate limiter"
sd-design-chat | "Design a chat app (WhatsApp-like)"
sd-design-notifications | "Design a notification system"
sd-design-news-feed | "Design a news feed"
sd-mock-round | The mock design round (timed, scored)
== cloud
cloud-what-is-cloud | What "the cloud" really is
cloud-regions-azs | Regions, Availability Zones and edge locations
cloud-shared-responsibility | The shared responsibility model
cloud-iam-policies | IAM policies - reading and writing permission JSON
cloud-iam-roles | IAM roles, STS and temporary credentials
cloud-security-groups-nacls | "Security groups and network ACLs: the two firewalls of a VPC"
cloud-ec2 | "EC2: renting a virtual server, from launch to terminate"
cloud-managed-databases | Managed databases (RDS, Multi-AZ, replicas, backups, DynamoDB)
cloud-dns-route53 | DNS in the cloud with Route 53
cloud-serverless-lambda | Serverless functions with AWS Lambda
cloud-terraform-iac | Terraform and infrastructure as code
cloud-monitoring-logging | Monitoring and logging with CloudWatch
cloud-break-fix | "Cloud break-fix drill: an unreachable web server and an S3 Access Denied"
== kubernetes
k8s-pods | "Pods: the smallest thing Kubernetes runs"
k8s-deployments-replicasets | Deployments and ReplicaSets
k8s-rolling-updates | Rolling updates and rollbacks
k8s-resources-oomkilled | "Requests, limits and OOMKilled"
k8s-statefulsets-daemonsets-jobs | StatefulSets, DaemonSets, Jobs and CronJobs
k8s-hpa | Autoscaling with the HorizontalPodAutoscaler
k8s-helm | "Helm: packaging an app as a chart, releases, upgrades and rollbacks"
k8s-incident-drill | "Incident drill: the shop is down (503 through the ingress)"
k8s-interview-drill | "Kubernetes interview drill: 25 questions, model answers and a timed terminal round"
== go-backend
go-setup-modules | Go setup, modules and your first binary
go-types-control-flow | Types, variables, loops and functions
go-http-server | "Your first HTTP server: net/http, handlers and httptest"
