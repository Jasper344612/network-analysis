package probe

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"math"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

const defaultMaxFrameSize = 16384

var probePing = [8]byte{'c', 't', 'l', 's'}

type writeFrame func(*http2.Framer) error

func frameBytes(prefix string, frames ...writeFrame) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(prefix)
	f := http2.NewFramer(&b, nil)
	f.AllowIllegalWrites = true
	for _, write := range frames {
		if err := write(f); err != nil {
			return nil, err
		}
	}
	return b.Bytes(), nil
}

func settings(f *http2.Framer) error { return f.WriteSettings() }

func invalidSettings(f *http2.Framer) error {
	return f.WriteSettings(http2.Setting{ID: http2.SettingMaxFrameSize, Val: defaultMaxFrameSize - 1})
}

func zeroWindow(f *http2.Framer) error  { return f.WriteWindowUpdate(0, 0) }
func pingACK(f *http2.Framer) error     { return f.WritePing(true, probePing) }
func pingRequest(f *http2.Framer) error { return f.WritePing(false, probePing) }

func h2InvalidPreface(o *observer, conn *tls.Conn) error {
	return sendH2Client(o, conn, "X"+http2.ClientPreface[1:], settings)
}

func h2MissingSettings(o *observer, conn *tls.Conn) error {
	return sendH2Client(o, conn, http2.ClientPreface, pingRequest)
}

func h2InvalidSettings(o *observer, conn *tls.Conn) error {
	return sendH2Client(o, conn, http2.ClientPreface, invalidSettings)
}

func h2ZeroWindow(o *observer, conn *tls.Conn) error {
	return sendH2Client(o, conn, http2.ClientPreface, settings, zeroWindow)
}

func h2WindowOverflow(o *observer, conn *tls.Conn) error {
	return sendH2Client(o, conn, http2.ClientPreface, settings, func(f *http2.Framer) error {
		return f.WriteWindowUpdate(0, math.MaxInt32)
	})
}

func h2InvalidPseudoHeader(o *observer, conn *tls.Conn) error {
	return sendH2Client(o, conn, http2.ClientPreface, settings, func(f *http2.Framer) error {
		return writeHeaders(f, 1,
			hpack.HeaderField{Name: ":scheme", Value: "https"},
			hpack.HeaderField{Name: ":path", Value: "/"},
			hpack.HeaderField{Name: ":authority", Value: "localhost"},
		)
	})
}

func h2UnsolicitedPingACK(o *observer, conn *tls.Conn) error {
	return sendH2Client(o, conn, http2.ClientPreface, settings, pingACK)
}

func h2FrameOnIdleStream(o *observer, conn *tls.Conn) error {
	return sendH2Client(o, conn, http2.ClientPreface, settings, func(f *http2.Framer) error {
		return f.WriteRSTStream(1, http2.ErrCodeCancel)
	})
}

func h2OversizedFrame(o *observer, conn *tls.Conn) error {
	wire, err := frameBytes(http2.ClientPreface, settings)
	if err != nil {
		return err
	}
	return exchangeH2(o, conn, wire, false, func(input *bufio.Reader, send sendH2) error {
		f := http2.NewFramer(nil, input)
		frame, err := f.ReadFrame()
		if err != nil {
			return err
		}
		initial, ok := frame.(*http2.SettingsFrame)
		if !ok || initial.IsAck() {
			return fmt.Errorf("expected initial peer SETTINGS")
		}
		limit := uint32(defaultMaxFrameSize)
		if value, ok := initial.Value(http2.SettingMaxFrameSize); ok {
			limit = value
		}
		if limit < defaultMaxFrameSize || limit >= 1<<24-1 {
			return fmt.Errorf("cannot probe oversized frame with reported MAX_FRAME_SIZE %d", limit)
		}
		// Only the header is needed by a peer that rejects the declared size.
		var header [9]byte
		length := limit + 1
		header[0], header[1], header[2] = byte(length>>16), byte(length>>8), byte(length)
		// Use an unknown frame type so stream-state rules do not add a
		// separate violation. The frame-size rule also applies to these.
		header[3] = 0xff
		o.watch()
		if err := send(header[:], true); err != nil {
			return err
		}
		return drainH2(f)
	})
}

func sendH2Client(o *observer, conn *tls.Conn, preface string, frames ...writeFrame) error {
	wire, err := frameBytes(preface, frames...)
	if err != nil {
		return err
	}
	return exchangeH2(o, conn, wire, true, func(input *bufio.Reader, _ sendH2) error {
		return drainH2(http2.NewFramer(nil, input))
	})
}

func h2Baseline(o *observer, conn *tls.Conn) error {
	wire, err := frameBytes(http2.ClientPreface, settings, pingRequest)
	if err != nil {
		return err
	}
	return exchangeH2(o, conn, wire, true, func(input *bufio.Reader, send sendH2) error {
		f := http2.NewFramer(nil, input)
		var gotSettings, gotACK, gotPing bool
		for !gotSettings || !gotACK || !gotPing {
			frame, err := f.ReadFrame()
			if err != nil {
				return err
			}
			switch frame := frame.(type) {
			case *http2.SettingsFrame:
				if frame.IsAck() {
					gotACK = true
				} else {
					if err := send.frames(false, (*http2.Framer).WriteSettingsAck); err != nil {
						return err
					}
					gotSettings = true
				}
			case *http2.PingFrame:
				gotPing = frame.IsAck() && frame.Data == probePing
			}
		}
		return errComplete
	})
}

type sendH2 func([]byte, bool) error

func (send sendH2) frames(applied bool, frames ...writeFrame) error {
	wire, err := frameBytes("", frames...)
	if err != nil {
		return err
	}
	return send(wire, applied)
}

// Keep reading while writing so flights and acknowledgments may cross in
// either order. A bounded queue limits work when the peer stops reading.
func exchangeH2(o *observer, conn *tls.Conn, wire []byte, markApplied bool, read func(*bufio.Reader, sendH2) error) error {
	type flight struct {
		wire    []byte
		applied bool
	}
	writes := make(chan flight, 8)
	writes <- flight{wire, markApplied}
	done := make(chan struct{})
	var writeErr error
	applied := false
	go func() {
		defer close(done)
		for next := range writes {
			if _, writeErr = conn.Write(next.wire); writeErr != nil {
				return
			}
			applied = applied || next.applied
		}
	}()
	send := func(wire []byte, mark bool) error {
		select {
		case <-done:
			return writeErr
		case writes <- flight{wire, mark}:
			return nil
		default:
			return fmt.Errorf("HTTP/2 probe write queue is full")
		}
	}
	readErr := read(bufio.NewReader(conn), send)
	close(writes)
	<-done
	o.result.Applied = o.result.Applied || applied
	if writeErr != nil {
		return writeErr
	}
	return readErr
}

func drainH2(f *http2.Framer) error {
	for {
		if _, err := f.ReadFrame(); err != nil {
			return err
		}
	}
}

func writeHeaders(f *http2.Framer, stream uint32, fields ...hpack.HeaderField) error {
	var block bytes.Buffer
	enc := hpack.NewEncoder(&block)
	for _, field := range fields {
		if err := enc.WriteField(field); err != nil {
			return err
		}
	}
	return f.WriteHeaders(http2.HeadersFrameParam{
		StreamID: stream, BlockFragment: block.Bytes(), EndHeaders: true, EndStream: true,
	})
}

type h2ServerBehavior int

const (
	h2ServeOK h2ServerBehavior = iota
	h2ServeInvalidSettings
	h2ServePingACK
	h2ServeGoAway
	h2ServeReset
	h2ServeZeroWindow
)

func h2Reply(behavior h2ServerBehavior) func(*observer, *tls.Conn) error {
	return func(o *observer, conn *tls.Conn) error {
		frames := []writeFrame{settings}
		switch behavior {
		case h2ServeInvalidSettings:
			frames = []writeFrame{invalidSettings}
		case h2ServePingACK:
			frames = append(frames, pingACK)
		case h2ServeGoAway:
			frames = append(frames, func(f *http2.Framer) error {
				return f.WriteGoAway(0, http2.ErrCodeNo, nil)
			})
		case h2ServeZeroWindow:
			frames = append(frames, zeroWindow)
		}
		wire, err := frameBytes("", frames...)
		if err != nil {
			return err
		}
		markApplied := behavior != h2ServeReset && behavior != h2ServeOK
		return exchangeH2(o, conn, wire, markApplied, func(input *bufio.Reader, send sendH2) error {
			var preface [len(http2.ClientPreface)]byte
			if _, err := io.ReadFull(input, preface[:]); err != nil {
				return err
			}
			if string(preface[:]) != http2.ClientPreface {
				return fmt.Errorf("expected client HTTP/2 connection preface")
			}
			f := http2.NewFramer(nil, input)
			if behavior != h2ServeOK && behavior != h2ServePingACK && behavior != h2ServeReset {
				return drainH2(f)
			}
			replied := false
			for {
				frame, err := f.ReadFrame()
				if err != nil {
					return err
				}
				switch frame := frame.(type) {
				case *http2.SettingsFrame:
					if !frame.IsAck() {
						if err := send.frames(false, (*http2.Framer).WriteSettingsAck); err != nil {
							return err
						}
					}
				case *http2.PingFrame:
					if !frame.IsAck() {
						data := frame.Data
						if err := send.frames(false, func(f *http2.Framer) error { return f.WritePing(true, data) }); err != nil {
							return err
						}
					}
				case *http2.HeadersFrame:
					if replied {
						continue
					}
					streamID := frame.StreamID
					err := send.frames(behavior != h2ServePingACK, func(f *http2.Framer) error {
						if behavior == h2ServeReset {
							return f.WriteRSTStream(streamID, http2.ErrCodeProtocol)
						}
						return writeHeaders(f, streamID, hpack.HeaderField{Name: ":status", Value: "200"})
					})
					if err != nil {
						return err
					}
					replied = true
				}
			}
		})
	}
}
