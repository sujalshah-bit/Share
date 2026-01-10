package diff

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/sujalshah-bit/share/internal/config"
)

type ChangeType string

const (
	Added     ChangeType = "ADDED"
	Removed   ChangeType = "REMOVED"
	Modified  ChangeType = "MODIFIED"
	Unchanged ChangeType = "UNCHANGED"
)

type Change[T string | int] struct {
	ChangeKey config.Field
	// we don't need a primary key when recording values that are added or removed.
	// we only need them for modified event.
	PrimaryKey T
	// only one value is used at a time.
	StringValue    *string
	IntValue       *int
	Intarray       []int
	ResourceValues []config.Resource
	PeerAddrValues []config.PeerAddr
}

// ChangeDetail represents a detailed change with context
type ChangeDetail struct {
	Path  string
	Value interface{} //TODO change this to Specific(Change) type.
	Type  ChangeType
}

// TraversalContext tracks traversal state
type TraversalContext struct {
	depth   int
	path    []string
	changes []ChangeDetail
}

// NewTraversalContext creates a new traversal context
func NewTraversalContext() *TraversalContext {
	return &TraversalContext{
		path:    make([]string, 0),
		changes: make([]ChangeDetail, 0),
	}
}

func (ctx *TraversalContext) push(segment string) {
	ctx.depth++
	ctx.path = append(ctx.path, segment)
}

func (ctx *TraversalContext) pop() {
	ctx.depth--
	if len(ctx.path) > 0 {
		ctx.path = ctx.path[:len(ctx.path)-1]
	}
}

// sender files folders are change values path is not
func (ctx *TraversalContext) DetectChanges(p, c *config.Config) []ChangeDetail {
	ctx.push("config")
	defer ctx.pop()

	if p == nil && c == nil {
		return ctx.changes
	}
	ctx.push("sender")
	ctx.isSenderChanged(p, c)
	ctx.pop()

	ctx.push("receiver")
	ctx.isReceiverChanged(p, c)
	ctx.pop()

	value := ctx.changes
	ctx.changes = []ChangeDetail{}
	return value
}

func (ctx *TraversalContext) isSenderChanged(prev, curr *config.Config) {

	ctx.push("paths")
	defer ctx.pop()
	if prev == nil {
		if curr.Sender == nil {
			return
		}
		// sender added
		ctx.push("files")
		ctx.equalResources([]config.Resource{}, curr.Sender.Paths.Files, config.FieldFilePath)
		ctx.pop()
		ctx.push("folder")
		ctx.equalResources([]config.Resource{}, curr.Sender.Paths.Folder, config.FieldFolderPath)

	} else if curr == nil {
		if prev.Sender == nil {
			return
		}
		// sender removed
		ctx.push("files")
		ctx.equalResources(prev.Sender.Paths.Files, []config.Resource{}, config.FieldFilePath)
		ctx.pop()
		ctx.push("folder")
		ctx.equalResources(prev.Sender.Paths.Folder, []config.Resource{}, config.FieldFolderPath)
		ctx.pop()

	} else {
		if curr.Sender == nil && prev.Sender == nil {
			return
		}
		// sender is present already
		ctx.push("files")
		ctx.equalResources(config.GetFilePaths(prev.Sender), config.GetFilePaths(curr.Sender), config.FieldFilePath)
		ctx.pop()
		ctx.push("folder")
		ctx.equalResources(config.GetFolderPaths(prev.Sender), config.GetFolderPaths(curr.Sender), config.FieldFolderPath)
		ctx.pop()

	}

}

func (ctx *TraversalContext) isReceiverChanged(
	prev, curr *config.Config,
) {
	ctx.push("peer_addr")
	defer ctx.pop()
	if curr == nil {
		if prev.Receiver == nil {
			return
		}
		_ = ctx.equalPeerAddrs(prev.Receiver.PeerAddr, []config.PeerAddr{})
	} else if prev == nil {
		if curr.Receiver == nil {
			return
		}
		_ = ctx.equalPeerAddrs([]config.PeerAddr{}, curr.Receiver.PeerAddr)
	} else {
		_ = ctx.equalPeerAddrs(config.GetPeerAddr(prev.Receiver), config.GetPeerAddr(curr.Receiver))
	}
}

func (ctx *TraversalContext) equalResources(a, b []config.Resource, key config.Field) bool {
	isEqual := true
	added := addedValues(a, b, func(p config.Resource) int { return p.ID })
	removed := removedValues(a, b, func(p config.Resource) int { return p.ID })

	if len(added) > 0 {
		ctx.recordChange(Change[int]{
			ChangeKey:      config.FieldResource,
			PrimaryKey:     -1,
			ResourceValues: added,
		}, Added)
		isEqual = false
	}

	if len(removed) > 0 {
		ctx.recordChange(Change[int]{
			ChangeKey:      config.FieldResource,
			PrimaryKey:     -1,
			ResourceValues: removed,
		}, Removed)
		isEqual = false
	}

	// 2. Detect modifications (identity-based, NOT index-based)
	prev := make(map[int]config.Resource, len(a))
	for _, r := range a {
		prev[r.ID] = r
	}

	for _, curr := range b {
		old, ok := prev[curr.ID]
		if !ok {
			continue // addition already handled
		}

		if old.Path != curr.Path {
			ctx.recordChange(
				Change[int]{
					ChangeKey:   key,
					PrimaryKey:  curr.ID,
					StringValue: &curr.Path,
				},
				Modified,
			)
			isEqual = false
		}
	}

	return isEqual
}

func (ctx *TraversalContext) equalPeerAddrs(a, b []config.PeerAddr) bool {
	isEqual := true

	added := addedValues(a, b, func(p config.PeerAddr) string { return p.Addr })
	removed := removedValues(a, b, func(p config.PeerAddr) string { return p.Addr })
	if len(added) > 0 {
		ctx.recordChange(Change[string]{
			ChangeKey:      config.FieldPeerAddr,
			PrimaryKey:     "",
			PeerAddrValues: added,
		}, Added)
		isEqual = false
	}

	if len(removed) > 0 {
		ctx.recordChange(Change[string]{
			ChangeKey:      config.FieldPeerAddr,
			PrimaryKey:     "",
			PeerAddrValues: removed,
		}, Removed)
		isEqual = false
	}

	prev := make(map[string]config.PeerAddr, len(a))
	for _, r := range a {
		prev[r.Addr] = r
	}

	for _, curr := range b {
		old, ok := prev[curr.Addr]
		if !ok {
			continue
		}
		if old.SaveDir != curr.SaveDir {
			ctx.recordChange(
				Change[string]{
					ChangeKey:      config.FieldSaveDir,
					PrimaryKey:     curr.Addr,
					StringValue:    &curr.SaveDir,
					PeerAddrValues: []config.PeerAddr{curr},
				},
				Modified)
			isEqual = false
		}

		if ok, added, removed := ctx.equalIntSlice(old.RequestedResources, curr.RequestedResources); !ok {
			isEqual = false
			if len(added) > 0 {
				ctx.recordChange(
					Change[string]{
						ChangeKey:  config.FieldRequestedResource,
						PrimaryKey: curr.Addr,
						Intarray:   added,
					},
					Modified)
			}
			if len(removed) > 0 {
				ctx.recordChange(
					Change[string]{
						ChangeKey:  config.FieldRequestedResource,
						PrimaryKey: curr.Addr,
						Intarray:   removed,
					},
					Modified)
			}
		}
	}
	return isEqual
}

func (ctx *TraversalContext) equalIntSlice(a, b []int) (bool, []int, []int) {
	isEqual := true
	added := addedValues(a, b, func(v int) int { return v })
	removed := removedValues(a, b, func(v int) int { return v })
	if len(added) > 0 {
		isEqual = false
	}

	if len(removed) > 0 {
		isEqual = false
	}
	return isEqual, added, removed
}

func (ctx *TraversalContext) recordChange(newVal interface{}, changeType ChangeType) {
	// Build path from ctx.path
	path := strings.Join(ctx.path, ".")

	ctx.changes = append(ctx.changes, ChangeDetail{
		Path:  path,
		Value: newVal,
		Type:  changeType,
	})
}

// removedValues returns elements present in A but missing in B (by primary key)
func removedValues[T any, K comparable](
	sliceA, sliceB []T,
	keyFn func(T) K,
) []T {
	setB := make(map[K]struct{}, len(sliceB))
	for _, v := range sliceB {
		setB[keyFn(v)] = struct{}{}
	}

	out := make([]T, 0)
	for _, v := range sliceA {
		if _, ok := setB[keyFn(v)]; !ok {
			out = append(out, v)
		}
	}
	return out
}

// addedValues returns elements present in B but missing in A (by primary key)
func addedValues[T any, K comparable](
	sliceA, sliceB []T,
	keyFn func(T) K,
) []T {
	setA := make(map[K]struct{}, len(sliceA))
	for _, v := range sliceA {
		setA[keyFn(v)] = struct{}{}
	}

	out := make([]T, 0)
	for _, v := range sliceB {
		if _, ok := setA[keyFn(v)]; !ok {
			out = append(out, v)
		}
	}
	return out
}
func (cd ChangeDetail) String() string {
	var sb strings.Builder

	sb.WriteString(string(cd.Type))
	sb.WriteString(" ")
	sb.WriteString(cd.Path)
	sb.WriteString(" : ")

	switch v := cd.Value.(type) {

	case Change[int]:
		sb.WriteString(formatIntChange(v))

	case Change[string]:
		sb.WriteString(formatStringChange(v))

	default:
		sb.WriteString("<unknown change type>")
	}

	return sb.String()
}

func formatIntChange(c Change[int]) string {
	switch {
	case c.StringValue != nil:
		return "id=" + itoa(c.PrimaryKey) + " value=" + *c.StringValue

	case c.IntValue != nil:
		return "id=" + itoa(c.PrimaryKey) + " value=" + itoa(*c.IntValue)

	case len(c.Intarray) > 0:
		return "id=" + itoa(c.PrimaryKey) + " values=" + fmt.Sprint(c.Intarray)

	case len(c.ResourceValues) > 0:
		return "resources=" + fmt.Sprint(c.ResourceValues)

	default:
		return "id=" + itoa(c.PrimaryKey)
	}
}

func formatStringChange(c Change[string]) string {
	switch {
	case c.StringValue != nil:
		return "key=" + c.PrimaryKey + " value=" + *c.StringValue

	case len(c.Intarray) > 0:
		return "key=" + c.PrimaryKey + " values=" + fmt.Sprint(c.Intarray)

	case len(c.PeerAddrValues) > 0:
		return "peers=" + fmt.Sprint(c.PeerAddrValues)

	default:
		return "key=" + c.PrimaryKey
	}
}

func itoa(v int) string {
	return strconv.Itoa(v)
}
