Sender: who will send the data.
Receiver: who will receives the data.

peer: can be both.

### Config File

- YAML format passed via CLI
- Specifies how peer operates and where to find resources
- Can't be empty.
- Must contain at least one role (sender or receiver) to start
- Watcher will watch it.

### Transfer Protocol
Receiver flow -> Sender flow.
#### Receiver
Receiver will ask for a resource to sender's peer. if accepted sender will will do a quick check(discussed in senders section) and then intiate data transfer.
[Q](#what-will-happen-if-sender-rejects-request-to-send-file)

#### Sender
Sender sends initial metadata about the resource
Checks if storing/transferring the resource is possible
If possible, proceeds to data transfer

 - Metadata Transfer
    1. Resource Availability Check
    1. Permission to create resource.
    1. Required Disk space availablity check. 


### Configuration Watch & Reconciliation
Goal: is to detect changes in file so that peer can do new op correctly. The old op/process going will not be affected by this.

1. Detect file modification event
1. Parse new configuration
1. Validate new configuration schema
1. if failed rollback to previous one.
1. Compute configuration diff:
    - senders fields and sub fields changed
    - receiver fields and sub fields changed
1. Update in-memory state

**NOTE**: Current processes will not be affected because of this. It will only affect new processes


The sender initiates because:
- Sender knows *when* files are ready to transfer
- Simpler firewall configuration (receiver just opens one port)
- Receiver doesn't need to poll or guess when files arrive
- More scalable if you have multiple senders

But both should authenticate each other:
- Receiver verifies sender is authorized (IP whitelist + token/certificate)
- Sender verifies it's connecting to correct receiver (prevents man-in-the-middle)  

**Functional Requirements:**
- **Authentication method**: IP whitelisting alone isn't secure. Add API keys, certificates, or token-based auth
1. **File integrity**: How do you verify files aren't corrupted? (checksums, hashing)
    - we can use checksums. There is no need for hashing for now. if we found the problem we can add hashing too.
1. **Resume capability**: What if connection drops mid1.transfer?
1. **Conflict resolution**: What if file already exists on receiver?
    - By default, skip that file or folder. configurable `--force` will delete the contents of already existed resource and create the new one.
1. **Directory structure**: Preserve folder hierarchy or flatten?
    - Yes.
1. **File filtering**: Which files to include/exclude? (by extension, size, age?)
    - Good feature if there is a complexity we can add it later if not we can implement it for our first release.

**Non-Functional Requirements:**
1. **Performance**: Target transfer speed? Compression before sending?
    - No need for compression as we are streaming but if benchmark favours compression then we add it too.
1. **Reliability**: Retry logic? Timeout settings?
1. **Security**: Encryption in transit (TLS/SSL)? At rest?
    - We should implement this.
1. **Network conditions**: Handle NAT traversal? Firewall restrictions?
    - For Now, as for the first release the app is only working for LAN, not for internet.
1. **Scalability**: One-to-one or one-to-many? Concurrent transfers?
    - One to * (s - r)
1. **Monitoring**: Logging, progress tracking, error reporting?
    - Also good to have but not the priority.
1. **Resource limits**: Bandwidth throttling? Disk space checks?
    - if there is an issue. No need for now.

## Suggested Flow

1. Configuration Phase (one-time setup):
   - user adds config file
   - create a prev version of cfg

1. Controller:
   - Check for any diff in prev(cfg) and current(cfg)
   - add desire states in queue.

1. Scheduler:
    - pull from the queue
    - perform the action like (new req and respective peer addr)
    - spin up gor to form a tcp connection

1. Connection Phase:
   - sender runs on tcp server
   - receiver initiates connection to sender via request

1. Sync Phase:
   - Sender respons with metadata (name, size, permission)
   - Receiver responsed ok if everything is good.

1. Transfer Phase:
   - Sender streams approved files and folders
   - Checksums verified on each file completion

1. Completion Phase:
   - Sender receives acknowledgment
   - Both log transaction
   - Connection closed or kept alive for next batch


## Questions to Consider

- Is this real-time streaming or batch transfers?
    - real-time streaming
- Same network or across internet?
    - for now same network.
- How many sender/receiver pairs?
- What happens if receiver is offline?
    - disconnect or fail
- Do you need transfer history/audit logs?
    - No
- Priority system for different files?
    - Not now we can think later.


## Non Goals
Distributed consensus for peer discovery
Automatic peer discovery (must be configured)
Built-in encryption (delegate to transport layer)
Request deduplication on rapid config changes

### What will happen if sender rejects request to send file?
- display it out. We can retry but that is not priority at the moment.


### Some facts
- id will be unique it can't be same and if you change only the id field the id it will consider as added or removed event not modified event.