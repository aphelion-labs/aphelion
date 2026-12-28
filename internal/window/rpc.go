package window

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
)

// The bytes of MessagePack that the window writes and reads, as the
// MessagePack specification names them (github.com/msgpack/msgpack,
// spec.md, "Formats"). Neovim's API speaks MessagePack-RPC over its socket
// (`:help rpc-connecting`, `:help msgpack-rpc` at Neovim 0.7.0).
const (
	mpFixMapLow, mpFixMapHigh     = 0x80, 0x8f // a map of up to 15 pairs, the count in the low 4 bits
	mpFixArrayLow, mpFixArrayHigh = 0x90, 0x9f // an array of up to 15 values, the count in the low 4 bits
	mpFixStrLow, mpFixStrHigh     = 0xa0, 0xbf // a string of up to 31 bytes, the length in the low 5 bits
	mpPosFixIntHigh               = 0x7f       // 0x00 to 0x7f: the number itself
	mpNegFixIntLow                = 0xe0       // 0xe0 to 0xff: -32 to -1
	mpNil                         = 0xc0
	mpFalse, mpTrue               = 0xc2, 0xc3
	mpBin8, mpBin16, mpBin32      = 0xc4, 0xc5, 0xc6
	mpExt8, mpExt16, mpExt32      = 0xc7, 0xc8, 0xc9
	mpFloat32, mpFloat64          = 0xca, 0xcb
	mpUint8, mpUint16             = 0xcc, 0xcd
	mpUint32, mpUint64            = 0xce, 0xcf
	mpInt8, mpInt16               = 0xd0, 0xd1
	mpInt32, mpInt64              = 0xd2, 0xd3
	mpFixExt1, mpFixExt16         = 0xd4, 0xd8 // 0xd4 to 0xd8: a type and 1, 2, 4, 8 or 16 bytes
	mpStr8, mpStr16, mpStr32      = 0xd9, 0xda, 0xdb
	mpArray16, mpArray32          = 0xdc, 0xdd
	mpMap16, mpMap32              = 0xde, 0xdf
	mpFixMask                     = 0x0f // the count of a fixmap or a fixarray
	mpFixStrMask                  = 0x1f // the length of a fixstr
	mpFixStrMax                   = 31
	mpFixArrayMax                 = 15
)

// The kinds of message of MessagePack-RPC: [0, id, method, params] asks, [1,
// id, error, result] answers, [2, method, params] tells (`:help
// msgpack-rpc`; github.com/msgpack-rpc/msgpack-rpc, spec.md).
const (
	rpcRequest  = 0
	rpcResponse = 1
	rpcFields   = 4 // of a request and of a response
	// Neovim's error in a response: [type, message] (`:help api-global`,
	// "error types", at Neovim 0.7.0).
	rpcErrorFields = 2
)

// callLua runs code, aphelion's own Lua, never text of a session's, in the
// Neovim on sock with args as its ... : one request of nvim_exec_lua, whose
// arguments reach Lua as values, so that no text of a folder is read as a
// command, a Lua chunk or an expression (design.md of change 80, D 4; draft
// ADR 0060). It waits for the answer until ctx ends, with no clock of its own
// (ADR 0001), and returns what the Lua returns or Neovim's error, such as
// one of the Lua.
func callLua(ctx context.Context, sock, code string, args ...any) (any, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", sock)
	if err != nil {
		return nil, fmt.Errorf("reach the Neovim on %s: %w", sock, err)
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	const id = 1 // the one request on this connection
	w := bufio.NewWriter(conn)
	if err := encode(w, []any{rpcRequest, id, "nvim_exec_lua", []any{code, args}}); err != nil {
		return nil, err
	}
	if err := w.Flush(); err != nil {
		return nil, fmt.Errorf("write to the Neovim on %s: %w", sock, ctxErr(ctx, err))
	}
	r := bufio.NewReader(conn)
	for {
		msg, err := decode(r)
		if err != nil {
			return nil, fmt.Errorf("read the Neovim on %s: %w", sock, ctxErr(ctx, err))
		}
		// Neovim may tell this channel something before it answers, which
		// is no answer.
		m, ok := msg.([]any)
		if !ok || len(m) != rpcFields || m[0] != int64(rpcResponse) || m[1] != int64(id) {
			continue
		}
		failure, result := m[2], m[3]
		if e, ok := failure.([]any); ok && len(e) == rpcErrorFields {
			return nil, fmt.Errorf("the Neovim on %s: %v", sock, e[1])
		} else if failure != nil {
			return nil, fmt.Errorf("the Neovim on %s: %v", sock, failure)
		}
		return result, nil
	}
}

// ctxErr is ctx's error once it has ended, and else err.
func ctxErr(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// encode writes v as MessagePack: nil, a bool, an int, a string, which
// Neovim reads as a String whatever bytes it holds, or a slice of those.
func encode(w *bufio.Writer, v any) error {
	switch v := v.(type) {
	case nil:
		return w.WriteByte(mpNil)
	case bool:
		if v {
			return w.WriteByte(mpTrue)
		}
		return w.WriteByte(mpFalse)
	case int:
		if v >= 0 && v <= mpPosFixIntHigh {
			return w.WriteByte(byte(v))
		}
		_ = w.WriteByte(mpInt64)
		return binary.Write(w, binary.BigEndian, int64(v))
	case string:
		switch n := len(v); {
		case n <= mpFixStrMax:
			_ = w.WriteByte(mpFixStrLow | byte(n))
		case n <= math.MaxUint32:
			_ = w.WriteByte(mpStr32)
			_ = binary.Write(w, binary.BigEndian, uint32(n))
		default:
			return errors.New("a string too long for MessagePack")
		}
		_, err := w.WriteString(v)
		return err
	case []string:
		return encodeArray(w, len(v), func(i int) any { return v[i] })
	case []int:
		return encodeArray(w, len(v), func(i int) any { return v[i] })
	case []any:
		return encodeArray(w, len(v), func(i int) any { return v[i] })
	}
	return fmt.Errorf("no MessagePack for %T", v)
}

// encodeArray writes an array of n values, each at(i).
func encodeArray(w *bufio.Writer, n int, at func(int) any) error {
	if n <= mpFixArrayMax {
		_ = w.WriteByte(mpFixArrayLow | byte(n))
	} else {
		_ = w.WriteByte(mpArray32)
		_ = binary.Write(w, binary.BigEndian, uint32(n))
	}
	for i := range n {
		if err := encode(w, at(i)); err != nil {
			return err
		}
	}
	return nil
}

// decode reads one MessagePack value: nil, a bool, an int64 (a uint64 above
// the int64s), a float64, a string for a string or binary, a []any for an
// array, a map[any]any for a map, and nil for an extension, such as a
// buffer's handle.
func decode(r *bufio.Reader) (any, error) {
	b, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	switch {
	case b <= mpPosFixIntHigh:
		return int64(b), nil
	case b >= mpNegFixIntLow:
		return int64(int8(b)), nil
	case b >= mpFixMapLow && b <= mpFixMapHigh:
		return decodeMap(r, int(b&mpFixMask))
	case b >= mpFixArrayLow && b <= mpFixArrayHigh:
		return decodeArray(r, int(b&mpFixMask))
	case b >= mpFixStrLow && b <= mpFixStrHigh:
		return readString(r, int(b&mpFixStrMask))
	case b >= mpFixExt1 && b <= mpFixExt16:
		_, err := r.Discard(1 + 1<<(b-mpFixExt1)) // its type and data
		return nil, err
	}
	switch b {
	case mpNil:
		return nil, nil
	case mpFalse:
		return false, nil
	case mpTrue:
		return true, nil
	case mpBin8, mpStr8, mpBin16, mpStr16, mpBin32, mpStr32:
		n, err := readLen(r, b)
		if err != nil {
			return nil, err
		}
		return readString(r, n)
	case mpExt8, mpExt16, mpExt32:
		n, err := readLen(r, b)
		if err == nil {
			_, err = r.Discard(1 + n)
		}
		return nil, err
	case mpFloat32:
		var f float32
		err := binary.Read(r, binary.BigEndian, &f)
		return float64(f), err
	case mpFloat64:
		var f float64
		err := binary.Read(r, binary.BigEndian, &f)
		return f, err
	case mpUint8, mpUint16, mpUint32, mpUint64, mpInt8, mpInt16, mpInt32, mpInt64:
		return readInt(r, b)
	case mpArray16, mpArray32:
		n, err := readLen(r, b)
		if err != nil {
			return nil, err
		}
		return decodeArray(r, n)
	case mpMap16, mpMap32:
		n, err := readLen(r, b)
		if err != nil {
			return nil, err
		}
		return decodeMap(r, n)
	}
	return nil, fmt.Errorf("no MessagePack format 0x%02x", b)
}

// readLen reads the length that follows the format b: one byte for the 8s,
// two for the 16s, four for the 32s.
func readLen(r *bufio.Reader, b byte) (int, error) {
	switch b {
	case mpBin8, mpStr8, mpExt8:
		n, err := r.ReadByte()
		return int(n), err
	case mpBin16, mpStr16, mpExt16, mpArray16, mpMap16:
		var n uint16
		err := binary.Read(r, binary.BigEndian, &n)
		return int(n), err
	}
	var n uint32
	err := binary.Read(r, binary.BigEndian, &n)
	return int(n), err
}

// readInt reads the number of the format b.
func readInt(r *bufio.Reader, b byte) (any, error) {
	var err error
	read := func(v any) { err = binary.Read(r, binary.BigEndian, v) }
	switch b {
	case mpUint8:
		var v uint8
		read(&v)
		return int64(v), err
	case mpUint16:
		var v uint16
		read(&v)
		return int64(v), err
	case mpUint32:
		var v uint32
		read(&v)
		return int64(v), err
	case mpUint64:
		var v uint64
		read(&v)
		if v > math.MaxInt64 {
			return v, err
		}
		return int64(v), err
	case mpInt8:
		var v int8
		read(&v)
		return int64(v), err
	case mpInt16:
		var v int16
		read(&v)
		return int64(v), err
	case mpInt32:
		var v int32
		read(&v)
		return int64(v), err
	}
	var v int64
	read(&v)
	return v, err
}

// readString reads n bytes as a string.
func readString(r *bufio.Reader, n int) (string, error) {
	b := make([]byte, n)
	_, err := io.ReadFull(r, b)
	return string(b), err
}

// decodeArray reads n values.
func decodeArray(r *bufio.Reader, n int) ([]any, error) {
	a := make([]any, 0, min(n, r.Size())) // a length that lies costs no memory
	for range n {
		v, err := decode(r)
		if err != nil {
			return nil, err
		}
		a = append(a, v)
	}
	return a, nil
}

// decodeMap reads n pairs of a key and its value. A key that Go cannot use
// in a map, such as an array, keeps the pair out.
func decodeMap(r *bufio.Reader, n int) (map[any]any, error) {
	m := map[any]any{}
	for range n {
		k, err := decode(r)
		if err != nil {
			return nil, err
		}
		v, err := decode(r)
		if err != nil {
			return nil, err
		}
		switch k.(type) {
		case []any, map[any]any:
			continue
		}
		m[k] = v
	}
	return m, nil
}
