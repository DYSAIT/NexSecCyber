package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type targetsState struct {
	Active  string   `json:"active"`
	Targets []string `json:"targets"`
}

func normalizeTarget(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 2048 {
		return "", errors.New("URL inválida")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return "", errors.New("URL deve ser http(s)://host[/caminho], sem credenciais")
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f || r == ' ' {
			return "", errors.New("URL contém caracteres inválidos")
		}
	}
	return raw, nil
}

func targetsFile(dir string) string {
	return filepath.Join(dir, "targets.json")
}

func loadTargets(dir string) (targetsState, error) {
	var state targetsState
	data, err := os.ReadFile(targetsFile(dir))
	if err != nil {
		if os.IsNotExist(err) {
			return targetsState{Targets: []string{}}, nil
		}
		return state, err
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return state, fmt.Errorf("targets.json inválido: %w", err)
	}
	if state.Targets == nil {
		state.Targets = []string{}
	}
	return state, nil
}

func writeAtomic(path string, content string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Chmod(name, 0o644)
	return os.Rename(name, path)
}

func saveTargets(dir string, state targetsState) error {
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return err
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(targetsFile(dir), string(data)+"\n")
}

func (s *server) handleTargets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		state, err := loadTargets(s.targets)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, state)
	case http.MethodPost:
		if !requireJSON(w, r) {
			return
		}
		var payload struct {
			URL      string `json:"url"`
			Activate *bool  `json:"activate"`
		}
		if err := decodeBody(w, r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		target, err := normalizeTarget(payload.URL)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		state, err := loadTargets(s.targets)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		found := false
		for _, t := range state.Targets {
			if t == target {
				found = true
				break
			}
		}
		if !found {
			state.Targets = append(state.Targets, target)
		}
		if payload.Activate == nil || *payload.Activate || state.Active == "" {
			state.Active = target
		}
		if err := saveTargets(s.targets, state); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, state)
	default:
		writeError(w, http.StatusMethodNotAllowed, "método não permitido")
	}
}

func (s *server) handleTargetActive(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	var payload struct {
		URL string `json:"url"`
	}
	if err := decodeBody(w, r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	raw := strings.TrimSpace(payload.URL)
	state, err := loadTargets(s.targets)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if raw == "" {
		state.Active = ""
		if err := saveTargets(s.targets, state); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	target, err := normalizeTarget(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	found := false
	for _, t := range state.Targets {
		if t == target {
			found = true
			break
		}
	}
	if !found {
		writeError(w, http.StatusNotFound, "alvo não cadastrado")
		return
	}
	state.Active = target
	if err := saveTargets(s.targets, state); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (s *server) handleTargetRemove(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	var payload struct {
		URL string `json:"url"`
	}
	if err := decodeBody(w, r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	target := strings.TrimSpace(payload.URL)
	state, err := loadTargets(s.targets)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	kept := make([]string, 0, len(state.Targets))
	for _, t := range state.Targets {
		if t != target {
			kept = append(kept, t)
		}
	}
	if len(kept) == len(state.Targets) {
		writeError(w, http.StatusNotFound, fmt.Sprintf("alvo não cadastrado: %s", target))
		return
	}
	state.Targets = kept
	if state.Active == target {
		state.Active = ""
	}
	if err := saveTargets(s.targets, state); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, state)
}
