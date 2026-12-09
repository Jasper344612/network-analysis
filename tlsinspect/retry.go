package tlsinspect

import "slices"

// HelloRetry summarizes the first plaintext HRR and its following ClientHello.
type HelloRetry struct {
	SelectedGroup      *uint16      `json:"selected_group,omitempty"`
	Cookie             bool         `json:"cookie"`
	ClientHelloChanges *HelloChange `json:"client_hello_changes,omitempty"`
}

type HelloChange struct {
	BeforeLength          int      `json:"before_length"`
	AfterLength           int      `json:"after_length"`
	AddedExtensions       []uint16 `json:"added_extensions,omitempty"`
	RemovedExtensions     []uint16 `json:"removed_extensions,omitempty"`
	ExtensionOrderChanged bool     `json:"extension_order_changed,omitempty"`
	BeforeKeyShares       []uint16 `json:"before_key_shares,omitempty"`
	AfterKeyShares        []uint16 `json:"after_key_shares,omitempty"`
	CookieAdded           bool     `json:"cookie_added,omitempty"`
	EarlyDataRemoved      bool     `json:"early_data_removed,omitempty"`
	BeforePadding         *int     `json:"before_padding,omitempty"`
	AfterPadding          *int     `json:"after_padding,omitempty"`
}

func summarizeHelloRetry(client, server Direction) *HelloRetry {
	for _, m := range server.Handshakes {
		if m.Epoch != "" || m.Hello == nil || !m.Hello.HelloRetryRequest {
			continue
		}
		h := &HelloRetry{SelectedGroup: m.Hello.SelectedGroup, Cookie: m.Hello.Cookie}
		var first *Handshake
		for _, ch := range client.Handshakes {
			if ch.Epoch != "" || ch.Type != "client_hello" || ch.Hello == nil {
				continue
			}
			if first == nil {
				first = &ch
			} else {
				h.ClientHelloChanges = CompareHellos(*first, ch)
				break
			}
		}
		return h
	}
	return nil
}

// CompareHellos describes changes without copying connection-specific bytes.
func CompareHellos(before, after Handshake) *HelloChange {
	a, b := before.Hello, after.Hello
	if a == nil || b == nil {
		return nil
	}
	c := &HelloChange{
		BeforeLength: before.Length, AfterLength: after.Length,
		CookieAdded: !a.Cookie && b.Cookie, EarlyDataRemoved: a.EarlyData && !b.EarlyData,
		BeforePadding: a.Padding, AfterPadding: b.Padding,
	}
	ids := func(h *Hello) []uint16 {
		var out []uint16
		for _, ext := range h.Extensions {
			out = append(out, normalizeGREASE(ext.ID))
		}
		return out
	}
	x, y := ids(a), ids(b)
	c.ExtensionOrderChanged = !slices.Equal(x, y)
	c.AddedExtensions, c.RemovedExtensions = unmatched(y, x), unmatched(x, y)
	for _, share := range a.KeyShares {
		c.BeforeKeyShares = append(c.BeforeKeyShares, normalizeGREASE(share.Group))
	}
	for _, share := range b.KeyShares {
		c.AfterKeyShares = append(c.AfterKeyShares, normalizeGREASE(share.Group))
	}
	return c
}

func normalizeGREASE(value uint16) uint16 {
	if IsGREASE(value) {
		return 0x0a0a
	}
	return value
}

func unmatched(ids, other []uint16) []uint16 {
	counts := make(map[uint16]int)
	for _, id := range other {
		counts[id]++
	}
	var missing []uint16
	for _, id := range ids {
		if counts[id] == 0 {
			missing = append(missing, id)
		} else {
			counts[id]--
		}
	}
	return missing
}
