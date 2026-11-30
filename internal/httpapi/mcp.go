package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/mauriballes/budget/internal/auth"
	"github.com/mauriballes/budget/internal/money"
)

// /mcp is the agent door for MCP clients such as Puck: stateless Streamable
// HTTP, one JSON-RPC message per POST, tools only. It runs behind
// requireAgent, so every call is the token's user, and its tools only read
// balances or save drafts; nothing posts without a user confirm.

var mcpVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26"}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (s *Server) mcp(w http.ResponseWriter, r *http.Request, u *auth.User) {
	var req rpcRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"jsonrpc": "2.0", "id": nil, "error": rpcError{-32700, "parse error: one JSON-RPC message per request"}})
		return
	}
	// Notifications and client responses carry no reply.
	if len(req.ID) == 0 || req.Method == "" {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	result, rerr := s.mcpDispatch(u.ID, req)
	resp := map[string]any{"jsonrpc": "2.0", "id": req.ID}
	if rerr != nil {
		resp["error"] = rerr
	} else {
		resp["result"] = result
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) mcpDispatch(userID int64, req rpcRequest) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		json.Unmarshal(req.Params, &p)
		v := mcpVersions[0]
		if slices.Contains(mcpVersions, p.ProtocolVersion) {
			v = p.ProtocolVersion
		}
		return map[string]any{
			"protocolVersion": v,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]string{"name": "budget", "version": "1"},
			"instructions":    "Mauricio's envelope budget in BOB and USD. add_note saves spending notes (often in Spanish) as drafts he confirms in the app; tell him the notice it returns, especially when a category is empty. Amounts are integer minor units: 4000 BOB is 40.00 Bs.",
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": mcpTools}, nil
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, &rpcError{-32602, "invalid params"}
		}
		if len(p.Arguments) == 0 || string(p.Arguments) == "null" {
			p.Arguments = json.RawMessage("{}")
		}
		var text string
		var data any
		var err error
		switch p.Name {
		case "add_note":
			text, data, err = s.toolAddNote(userID, p.Arguments)
		case "list_categories":
			text, data, err = s.toolListCategories(userID, p.Arguments)
		case "ready_to_assign":
			text, data, err = s.toolReadyToAssign(userID)
		default:
			return nil, &rpcError{-32602, "unknown tool: " + p.Name}
		}
		if err != nil {
			// Input problems go back to the agent so it can correct itself.
			return map[string]any{"isError": true, "content": []map[string]string{{"type": "text", "text": err.Error()}}}, nil
		}
		return map[string]any{
			"content":           []map[string]string{{"type": "text", "text": text}},
			"structuredContent": data,
		}, nil
	default:
		return nil, &rpcError{-32601, "method not found: " + req.Method}
	}
}

var mcpTools = []map[string]any{
	{
		"name":        "add_note",
		"title":       "Add spending note",
		"description": "Save a spending note as a draft for the user to confirm in the budget app. Notes can be in Spanish and need not include an amount, e.g. \"desayuno con queso y una coca 25 bs\". Jev suggests a category; the result says how that category stands this month. Repeat its text to the user.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"text":       map[string]any{"type": "string", "description": "The note as the user said it."},
				"currency":   map[string]any{"type": "string", "enum": []string{"BOB", "USD"}, "description": "Only when the user said it and the text does not."},
				"account_id": map[string]any{"type": "integer", "description": "Optional account the money came from."},
			},
			"required": []string{"text"},
		},
		"annotations": map[string]any{"readOnlyHint": false, "destructiveHint": false, "idempotentHint": false, "openWorldHint": false},
	},
	{
		"name":        "list_categories",
		"title":       "List budget categories",
		"description": "List this month's budget categories with assigned, activity, and available amounts (integer minor units), and which are empty (nothing available). Hidden categories are left out.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"currency":   map[string]any{"type": "string", "enum": []string{"BOB", "USD"}},
				"empty_only": map[string]any{"type": "boolean", "description": "Only categories with nothing available."},
			},
		},
		"annotations": map[string]any{"readOnlyHint": true, "openWorldHint": false},
	},
	{
		"name":        "ready_to_assign",
		"title":       "Ready to Assign",
		"description": "How much money is waiting to be assigned to categories, per currency (integer minor units).",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		"annotations": map[string]any{"readOnlyHint": true, "openWorldHint": false},
	},
}

func strictArgs(raw json.RawMessage, v any) error {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid arguments: %v", err)
	}
	return nil
}

func (s *Server) toolAddNote(userID int64, raw json.RawMessage) (string, any, error) {
	var a struct {
		Text      string  `json:"text"`
		Currency  *string `json:"currency"`
		AccountID *int64  `json:"account_id"`
	}
	if err := strictArgs(raw, &a); err != nil {
		return "", nil, err
	}
	if strings.TrimSpace(a.Text) == "" {
		return "", nil, errors.New("text is required")
	}
	res, err := s.addNote(userID, a.Text, a.AccountID, a.Currency)
	if err != nil {
		return "", nil, err
	}
	text := "Draft saved; no category suggested. Confirm it in the inbox."
	if res.Category != nil {
		text = res.Category.Notice
	}
	if res.ParseError != nil {
		text += " The amount still needs fixing on confirm: " + *res.ParseError + "."
	}
	return text, res, nil
}

type mcpCategory struct {
	ID        int64  `json:"id"`
	Group     string `json:"group"`
	Name      string `json:"name"`
	Currency  string `json:"currency"`
	Assigned  int64  `json:"assigned"`
	Activity  int64  `json:"activity"`
	Available int64  `json:"available"`
	Empty     bool   `json:"empty"`
}

func (s *Server) toolListCategories(userID int64, raw json.RawMessage) (string, any, error) {
	var a struct {
		Currency  string `json:"currency"`
		EmptyOnly bool   `json:"empty_only"`
	}
	if err := strictArgs(raw, &a); err != nil {
		return "", nil, err
	}
	month := time.Now().In(laPazTZ()).Format("2006-01")
	plan, err := s.Ledger.Plan(userID, month)
	if err != nil {
		return "", nil, err
	}
	cats := []mcpCategory{}
	var lines []string
	for _, g := range plan.Groups {
		for _, c := range g.Categories {
			empty := c.Available <= 0
			if c.Hidden || (a.Currency != "" && c.Currency != a.Currency) || (a.EmptyOnly && !empty) {
				continue
			}
			cats = append(cats, mcpCategory{c.ID, g.Name, c.Name, c.Currency, c.Assigned, c.Activity, c.Available, empty})
			mark := ""
			if empty {
				mark = " (empty)"
			}
			lines = append(lines, fmt.Sprintf("%s / %s: %s %s available%s", g.Name, c.Name, money.Format(c.Available), c.Currency, mark))
		}
	}
	text := strings.Join(lines, "\n")
	if len(cats) == 0 {
		text = "No categories match."
		if a.EmptyOnly {
			text = "No empty categories this month."
		}
	}
	return month + "\n" + text, map[string]any{"month": month, "categories": cats}, nil
}

func (s *Server) toolReadyToAssign(userID int64) (string, any, error) {
	plan, err := s.Ledger.Plan(userID, time.Now().In(laPazTZ()).Format("2006-01"))
	if err != nil {
		return "", nil, err
	}
	var parts []string
	for _, b := range plan.ReadyToAssign {
		parts = append(parts, money.Format(b.Amount)+" "+b.Currency)
	}
	return "Ready to Assign: " + strings.Join(parts, ", ") + ".", map[string]any{"ready_to_assign": plan.ReadyToAssign}, nil
}
