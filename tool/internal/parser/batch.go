// CRC: crc-Trajectory.md | Seq: seq-queue-item.md#2.3 | R589
package parser

// Batch gathers edits to several files and writes all of them or none. Edits to the same
// file are chained in the order added, each rendering the last one's output, so two writes
// to one carve or one design.md compose rather than the second discarding the first. Every
// file is rendered — and so read back by its reader — before any is written, so a refusal,
// a read-back panic included, leaves every file as it was and says so truthfully.
type Batch struct {
	order   []string
	renders map[string][]func(string) (string, error)
}

// Add queues one edit to path.
func (b *Batch) Add(path string, render func(src string) (string, error)) {
	if b.renders == nil {
		b.renders = map[string][]func(string) (string, error){}
	}
	if _, seen := b.renders[path]; !seen {
		b.order = append(b.order, path)
	}
	b.renders[path] = append(b.renders[path], render)
}

// Write renders every file, then writes the ones whose bytes changed, in the order their
// first edit was added, and returns those paths. R468 — an unchanged render is not written.
func (b *Batch) Write() (written []string, err error) {
	srcs := make([]string, len(b.order))
	outs := make([]string, len(b.order))
	for i, path := range b.order {
		chain := b.renders[path]
		srcs[i], outs[i], err = renderFile(path, func(src string) (string, error) {
			for _, render := range chain {
				out, err := render(src)
				if err != nil {
					return "", err
				}
				src = out
			}
			return src, nil
		})
		if err != nil {
			return nil, err
		}
	}
	for i, path := range b.order {
		if outs[i] == srcs[i] {
			continue
		}
		if err := writeFile(path, outs[i]); err != nil {
			return written, err
		}
		written = append(written, path)
	}
	return written, nil
}
