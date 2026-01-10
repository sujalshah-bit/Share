# What was the actual problem? (very concrete)

You had **one real problem**, not many.

### The problem

> **Your worker/dispatcher needs to “do something” with a `ChangeDetail`, but that “something” involves networking (TCP), and networking should not be baked into the worker logic.**

More explicitly:

* `dispatcher` must:

  * manage concurrency
  * spawn workers
  * consume from `queue`

* but **must NOT**:

  * know how to dial peers
  * know TCP protocol details
  * know how files are transferred

If you put TCP logic directly in dispatcher:

* dispatcher becomes untestable
* TCP is tightly coupled to concurrency
* adding another transport later becomes painful

So the core issue was **coupling**

## 2️⃣ What went wrong *before* the fix

Without the interface, you had two bad options:

### Option A (bad): TCP logic inside dispatcher

```go
func (d *Dispatcher) worker() {
	conn, _ := net.Dial(...)
}
```

Problems:

* dispatcher imports `net`
* worker pool tied to TCP forever
* impossible to test without real network

---

### Option B (also bad): Dispatcher calling server directly

```go
server.Send(...)
```

Problems:

* circular dependency (`dispatcher ↔ server`)
* server now means both inbound & outbound
* unclear responsibility

---

## 3️⃣ What did the interface solve?

The interface solved **exactly one thing**:

> It allowed the dispatcher to say
> **“I don’t care HOW the work is done, I only care THAT it is done.”**

That’s it.

```go
type Fetcher interface {
	Fetch(ctx context.Context, c ChangeDetail) error
}
```

Dispatcher depends on this **behavior**, not an implementation.

---

## 4️⃣ Which design principle is this? (by name)

### 🔹 Dependency Inversion Principle (DIP)

> High-level modules should not depend on low-level modules.
> Both should depend on abstractions.

* **High-level** → dispatcher (workflow, concurrency)
* **Low-level** → TCP networking
* **Abstraction** → `Fetcher` interface

Dispatcher now depends on an interface, not `net.Dial`.

---

## 5️⃣ Which design pattern is this?

### 🔹 Strategy Pattern (in Go form)

You selected a **strategy at runtime**:

* Today: `TCPFetcher`
* Tomorrow: `HTTPFetcher`
* Tests: `FakeFetcher`

All satisfy the same interface.

This is the Strategy pattern, implemented idiomatically in Go (interfaces, not classes).

---

## 6️⃣ Why did we *know* an interface was needed?

This is the most important question you asked.

### The signal was this sentence you wrote:

> *“handle does a net.Dial to another peer and send file”*

That tells us:

* this logic is:

  * slow
  * side-effect heavy
  * failure-prone
  * environment-dependent

And **dispatcher must not depend on environment**.

Whenever you see:

* net
* os
* filesystem
* database
* HTTP

👉 **and** the caller is orchestration code
👉 **you need an interface**

That’s the rule.

## 8️⃣ What principle we also followed (implicitly)

### 🔹 Single Responsibility Principle (SRP)

Before:

* dispatcher did concurrency + TCP

After:

* dispatcher → concurrency only
* transport → networking only

Each package has **one reason to change**.

---

## 9️⃣ Final summary (pin this)

### Problem

> Dispatcher needed to trigger network work without knowing network details.

### Solution

* Introduced an interface (`Fetcher`)
* Dispatcher depends on behavior, not TCP

### Principles used

* **Dependency Inversion Principle**
* **Single Responsibility Principle**

### Pattern used

* **Strategy Pattern**

### How we knew an interface was needed

> When high-level orchestration code touches environment-specific logic, decouple with an abstraction.

---

If you want next, I can:

* show you **how this looks wrong when NOT done**
* or explain **when NOT to introduce an interface**
* or review your dispatcher code with this lens

Just tell me.
