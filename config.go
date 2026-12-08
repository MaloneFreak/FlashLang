package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// ProviderSettings guarda o que o usuário configurou para cada provedor de API.
type ProviderSettings struct {
	BaseURL string `json:"base_url,omitempty"`
	APIKey  string `json:"api_key,omitempty"`
	Model   string `json:"model,omitempty"`
}

// LocalSettings descreve o modelo local escolhido.
type LocalSettings struct {
	ModelID string `json:"model_id,omitempty"`
	Name    string `json:"name,omitempty"`
	Repo    string `json:"repo,omitempty"`
	File    string `json:"file,omitempty"`
	GPU     bool   `json:"gpu"`
	CtxSize int    `json:"ctx_size,omitempty"`
	Threads int    `json:"threads,omitempty"`
}

// Config é salvo em data/config.json.
type Config struct {
	Mode           string                       `json:"mode"` // "", "api" ou "local"
	ActiveProvider string                       `json:"active_provider,omitempty"`
	Providers      map[string]*ProviderSettings `json:"providers,omitempty"`
	Local          LocalSettings                `json:"local"`
	TargetLanguage string                       `json:"target_language,omitempty"`
	NativeLanguage string                       `json:"native_language,omitempty"`
}

type ConfigStore struct {
	mu   sync.Mutex
	path string
	cfg  Config
}

func newConfigStore(dataDir string) (*ConfigStore, error) {
	s := &ConfigStore{path: filepath.Join(dataDir, "config.json")}
	data, err := os.ReadFile(s.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &s.cfg); err != nil {
			// Config corrompida: guarda uma cópia e recomeça, em vez de travar o app.
			_ = os.Rename(s.path, s.path+".corrompido")
			s.cfg = Config{}
		}
	}
	s.applyDefaultsLocked()
	return s, nil
}

func (s *ConfigStore) applyDefaultsLocked() {
	if s.cfg.Providers == nil {
		s.cfg.Providers = map[string]*ProviderSettings{}
	}
	if !IsValidLanguage(s.cfg.TargetLanguage) {
		s.cfg.TargetLanguage = defaultTargetLanguage
	}
	if _, ok := GetNativeLanguage(s.cfg.NativeLanguage); !ok {
		s.cfg.NativeLanguage = defaultNativeLanguage
	}
}

// Get devolve uma cópia profunda da configuração atual.
func (s *ConfigStore) Get() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.cfg
	c.Providers = make(map[string]*ProviderSettings, len(s.cfg.Providers))
	for k, v := range s.cfg.Providers {
		cp := *v
		c.Providers[k] = &cp
	}
	return c
}

// Update aplica uma alteração e salva no disco.
func (s *ConfigStore) Update(fn func(c *Config)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.cfg)
	s.applyDefaultsLocked()
	data, err := json.MarshalIndent(s.cfg, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(s.path, data, 0o600)
}

// DeckStore guarda os baralhos por idioma em data/decks/<lang>.json.
// Na primeira abertura da v2, migra automaticamente o baralho antigo (data/deck.json)
// para o baralho de alemão (data/decks/de.json), mantendo um backup em data/deck.v1.bak.json.
type DeckStore struct {
	mu         sync.Mutex
	dataDir    string
	decksDir   string
	legacyPath string
}

func newDeckStore(dataDir string) *DeckStore {
	d := &DeckStore{
		dataDir:    dataDir,
		decksDir:   filepath.Join(dataDir, "decks"),
		legacyPath: filepath.Join(dataDir, "deck.json"),
	}
	d.migrateLegacyLocked()
	return d
}

func (d *DeckStore) langPath(lang string) string {
	return filepath.Join(d.decksDir, lang+".json")
}

// normalizeCardMap garante campos multilíngues (phrase, translation, language, native_language)
// sem perder campos legados nem metadados extras definidos pela interface.
func normalizeCardMap(card map[string]any, fallbackLang string, markLegacy bool) map[string]any {
	lang, _ := card["language"].(string)
	if !IsValidLanguage(lang) {
		lang = fallbackLang
		if !IsValidLanguage(lang) {
			lang = defaultTargetLanguage
		}
	}
	card["language"] = lang

	nativeLang, _ := card["native_language"].(string)
	if _, ok := GetNativeLanguage(nativeLang); !ok {
		card["native_language"] = defaultNativeLanguage
	}

	phrase, _ := card["phrase"].(string)
	german, _ := card["german"].(string)
	if phrase == "" && german != "" {
		card["phrase"] = german
	}

	translation, _ := card["translation"].(string)
	pt, _ := card["pt"].(string)
	if translation == "" && pt != "" {
		card["translation"] = pt
	}

	if markLegacy {
		if _, exists := card["legacyOrigin"]; !exists {
			card["legacyOrigin"] = "FlashGerman"
		}
	}
	return card
}

func (d *DeckStore) migrateLegacyLocked() {
	data, err := os.ReadFile(d.legacyPath)
	if err != nil {
		return
	}
	// Se já existe baralho de alemão na v2, não sobrescreve.
	if _, err := os.Stat(d.langPath(defaultTargetLanguage)); err == nil {
		return
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '[' || !json.Valid(trimmed) {
		_ = os.Rename(d.legacyPath, d.legacyPath+".corrompido")
		return
	}
	var rawCards []map[string]any
	if err := json.Unmarshal(trimmed, &rawCards); err != nil {
		_ = os.Rename(d.legacyPath, d.legacyPath+".corrompido")
		return
	}
	grouped := map[string][]map[string]any{defaultTargetLanguage: {}}
	for _, card := range rawCards {
		if card == nil {
			continue
		}
		norm := normalizeCardMap(card, defaultTargetLanguage, true)
		lang := norm["language"].(string)
		grouped[lang] = append(grouped[lang], norm)
	}
	for lang, cards := range grouped {
		encoded, err := json.Marshal(cards)
		if err != nil {
			return
		}
		if err := writeFileAtomic(d.langPath(lang), encoded, 0o644); err != nil {
			return
		}
	}
	backupPath := filepath.Join(d.dataDir, "deck.v1.bak.json")
	if _, err := os.Stat(backupPath); errors.Is(err, os.ErrNotExist) {
		_ = os.Rename(d.legacyPath, backupPath)
	} else {
		_ = os.Remove(d.legacyPath)
	}
}

func (d *DeckStore) readLanguageLocked(lang string) ([]map[string]any, error) {
	path := d.langPath(lang)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return []map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '[' || !json.Valid(data) {
		_ = os.Rename(path, path+".corrompido")
		return []map[string]any{}, nil
	}
	var cards []map[string]any
	if err := json.Unmarshal(data, &cards); err != nil {
		_ = os.Rename(path, path+".corrompido")
		return []map[string]any{}, nil
	}
	out := make([]map[string]any, 0, len(cards))
	for _, c := range cards {
		if c == nil {
			continue
		}
		out = append(out, normalizeCardMap(c, lang, false))
	}
	return out, nil
}

// LoadLanguage carrega o baralho de um idioma específico.
func (d *DeckStore) LoadLanguage(lang string) (json.RawMessage, error) {
	if !IsValidLanguage(lang) {
		return nil, errors.New("idioma desconhecido")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	cards, err := d.readLanguageLocked(lang)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(cards)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(encoded), nil
}

// SaveLanguage salva o baralho de um idioma específico em data/decks/<lang>.json.
func (d *DeckStore) SaveLanguage(lang string, raw json.RawMessage) error {
	if !IsValidLanguage(lang) {
		return errors.New("idioma desconhecido")
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '[' || !json.Valid(raw) {
		return errors.New("o baralho precisa ser uma lista JSON")
	}
	var cards []map[string]any
	if err := json.Unmarshal(raw, &cards); err != nil {
		return errors.New("o baralho precisa ser uma lista de cartões JSON")
	}
	norm := make([]map[string]any, 0, len(cards))
	for _, c := range cards {
		if c == nil {
			continue
		}
		c["language"] = lang
		norm = append(norm, normalizeCardMap(c, lang, false))
	}
	encoded, err := json.Marshal(norm)
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return writeFileAtomic(d.langPath(lang), encoded, 0o644)
}

// Load devolve todos os cartões de todos os idiomas combinados.
func (d *DeckStore) Load() (json.RawMessage, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	all := make([]map[string]any, 0)
	for _, lang := range supportedLanguages {
		cards, err := d.readLanguageLocked(lang.Code)
		if err != nil {
			return nil, err
		}
		all = append(all, cards...)
	}
	encoded, err := json.Marshal(all)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(encoded), nil
}

// Save grava uma lista completa de cartões, separando automaticamente por idioma.
func (d *DeckStore) Save(raw json.RawMessage) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '[' || !json.Valid(raw) {
		return errors.New("o baralho precisa ser uma lista JSON")
	}
	var cards []map[string]any
	if err := json.Unmarshal(raw, &cards); err != nil {
		return errors.New("o baralho precisa ser uma lista de cartões JSON")
	}
	grouped := make(map[string][]map[string]any, len(supportedLanguages))
	for _, lang := range supportedLanguages {
		grouped[lang.Code] = []map[string]any{}
	}
	for _, c := range cards {
		if c == nil {
			continue
		}
		norm := normalizeCardMap(c, defaultTargetLanguage, false)
		lang := norm["language"].(string)
		grouped[lang] = append(grouped[lang], norm)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, lang := range supportedLanguages {
		langCards := grouped[lang.Code]
		// Só escreve arquivo vazio se já existia baralho desse idioma antes.
		if len(langCards) == 0 {
			if _, err := os.Stat(d.langPath(lang.Code)); errors.Is(err, os.ErrNotExist) {
				continue
			}
		}
		encoded, err := json.Marshal(langCards)
		if err != nil {
			return err
		}
		if err := writeFileAtomic(d.langPath(lang.Code), encoded, 0o644); err != nil {
			return err
		}
	}
	return nil
}
