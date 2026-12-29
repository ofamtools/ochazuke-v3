package ochazuke

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
)

// RPCRequest is one JSON-line request in Wave 4's Bright Extension Page protocol.
type RPCRequest struct {
	ID     uint64          `json:"id,omitempty"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

// RPCResponse is one JSON-line response emitted by ServeBright.
type RPCResponse struct {
	ID    uint64 `json:"id,omitempty"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// HostSyncMessage carries host-side overrides (remapped keys, theme tokens) sent via `host.sync`.
type HostSyncMessage struct {
	Bindings map[string]string `json:"bindings,omitempty"`
}

// ServeBright serves app over newline-delimited JSON-RPC (stdio or o-hostkit/rpcpipe)
// implementing Bright's Wave 4 pure-data extension page contract:
//   - page.spec  -> PageSpec
//   - page.read  -> ReadResult (JSON rows, canvases, status, mode)
//   - page.do    -> ActionResult
//   - host.sync  -> acknowledges host binding/theme updates
func ServeBright(ctx context.Context, app App, in io.Reader, out io.Writer) error {
	if app == nil {
		return errors.New("ochazuke: nil App")
	}
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(out)

	for sc.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var req RPCRequest
		if err := json.Unmarshal(line, &req); err != nil {
			if werr := enc.Encode(RPCResponse{Error: "invalid json: " + err.Error()}); werr != nil {
				return werr
			}
			continue
		}
		resp := handleBrightRPC(app, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
		if res, ok := resp.Data.(ActionResult); ok && res.Quit {
			return nil
		}
	}
	return sc.Err()
}

func handleBrightRPC(app App, req RPCRequest) RPCResponse {
	resp := RPCResponse{ID: req.ID}
	switch req.Method {
	case "page.spec":
		resp.Data = app.Spec()
	case "page.read":
		var p ReadParams
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &p); err != nil {
				resp.Error = "page.read params: " + err.Error()
				return resp
			}
		}
		resp.Data = app.Read(p)
	case "page.do":
		var act ActionRequest
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &act); err != nil {
				resp.Error = "page.do params: " + err.Error()
				return resp
			}
		}
		resp.Data = app.Do(act)
	case "host.sync":
		var msg HostSyncMessage
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &msg); err != nil {
				resp.Error = "host.sync params: " + err.Error()
				return resp
			}
		}
		resp.Data = map[string]bool{"ok": true}
	default:
		resp.Error = "unknown method: " + req.Method
	}
	return resp
}
