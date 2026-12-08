package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// GenerateParams são as opções escolhidas na tela do gerador.
type GenerateParams struct {
	TargetLanguage string   `json:"target_language"`
	NativeLanguage string   `json:"native_language"`
	Theme          string   `json:"theme"`
	Tense          string   `json:"tense"`
	GrammarTopic   string   `json:"grammar_topic,omitempty"`
	Level          string   `json:"level"`
	Count          int      `json:"count"`
	Colloquial     bool     `json:"colloquial"`
	Pronunciation  bool     `json:"pronunciation"`
	ExcludePhrases []string `json:"exclude_phrases,omitempty"`
}

// Card é um cartão já normalizado, pronto para a interface.
type Card struct {
	Phrase         string `json:"phrase"`
	Translation    string `json:"translation"`
	Literal        string `json:"literal"`
	Tense          string `json:"tense"`
	Grammar        string `json:"grammar"`
	Pronunciation  string `json:"pronunciation"`
	Context        string `json:"context"`
	Language       string `json:"language,omitempty"`
	NativeLanguage string `json:"native_language,omitempty"`
}

func (p *GenerateParams) Validate() error {
	p.TargetLanguage = strings.ToLower(strings.TrimSpace(p.TargetLanguage))
	if p.TargetLanguage == "" {
		p.TargetLanguage = defaultTargetLanguage
	}
	lang, ok := GetLanguage(p.TargetLanguage)
	if !ok {
		return fmt.Errorf("idioma alvo não suportado: %q", p.TargetLanguage)
	}
	p.TargetLanguage = lang.Code

	p.NativeLanguage = strings.TrimSpace(p.NativeLanguage)
	if p.NativeLanguage == "" {
		p.NativeLanguage = defaultNativeLanguage
	}
	native, ok := GetNativeLanguage(p.NativeLanguage)
	if !ok {
		return fmt.Errorf("idioma nativo não suportado: %q", p.NativeLanguage)
	}
	p.NativeLanguage = native.Code

	p.Theme = strings.TrimSpace(p.Theme)
	if p.Theme == "" {
		return errors.New("escolha ou digite um tema")
	}
	if utf8.RuneCountInString(p.Theme) > 200 {
		return errors.New("o tema pode ter no máximo 200 caracteres")
	}
	if _, ok := lang.FindLevel(p.Level); !ok {
		p.Level = "A1-A2"
	}
	if _, ok := lang.FindTense(p.Tense); !ok {
		p.Tense = "mixed"
	}
	p.GrammarTopic = strings.ToLower(strings.TrimSpace(p.GrammarTopic))
	if p.GrammarTopic == "auto" {
		p.GrammarTopic = ""
	}
	if p.GrammarTopic != "" {
		if _, ok := lang.FindGrammarTopic(p.GrammarTopic); !ok {
			p.GrammarTopic = ""
		}
	}
	if p.Count < 1 {
		p.Count = 1
	}
	if p.Count > 30 {
		p.Count = 30
	}

	if len(p.ExcludePhrases) > 0 {
		clean := make([]string, 0, min(len(p.ExcludePhrases), 20))
		seen := map[string]bool{}
		totalChars := 0
		for _, s := range p.ExcludePhrases {
			s = strings.TrimSpace(s)
			if s == "" || utf8.RuneCountInString(s) > 160 {
				continue
			}
			k := strings.ToLower(s)
			if seen[k] {
				continue
			}
			if totalChars+len(s) > 1500 || len(clean) >= 20 {
				break
			}
			seen[k] = true
			totalChars += len(s)
			clean = append(clean, s)
		}
		p.ExcludePhrases = clean
	}
	return nil
}

func buildPrompts(p GenerateParams) (system, user string) {
	lang := GetLanguageOrDefault(p.TargetLanguage)
	native := GetNativeLanguageOrDefault(p.NativeLanguage)
	langLower := strings.ToLower(lang.Name)
	nativeLower := strings.ToLower(native.Name)
	tenseNames := lang.SpecificTenseNames()

	var rules strings.Builder
	ruleNum := 1
	addRule := func(text string) {
		fmt.Fprintf(&rules, "%d. %s\n", ruleNum, text)
		ruleNum++
	}
	addRule(fmt.Sprintf("As frases DEVEM ser expressões reais, faladas no cotidiano em %s (evite traduções ao pé da letra e frases engessadas de livro antigo).", langLower))
	addRule(fmt.Sprintf("Se um tempo verbal específico for pedido (%s), TODAS as frases devem usar esse tempo verbal.", tenseNames))
	for _, r := range lang.QualityRules {
		addRule(r)
	}
	addRule(fmt.Sprintf("As explicações gramaticais devem focar nas dificuldades de %s ao aprender %s (%s).", native.SpeakerDemonym, langLower, lang.GrammarFocusSummary))
	addRule(fmt.Sprintf("Quando a dica de pronúncia for pedida, destaque %s, de forma intuitiva para %s.", lang.PronunciationFocus, native.SpeakerDemonym))
	addRule(fmt.Sprintf("Não repita frases. Tradução, explicação gramatical e dica de pronúncia são escritas em %s (%s). O mini diálogo de contexto deve ser em %s, com tradução curta em %s.", nativeLower, native.ShortName, langLower, native.ShortName))

	system = fmt.Sprintf(`Você é um linguista nativo em %s (%s) e professor especializado em ensinar %s prático e real do dia a dia para %s.
Seu objetivo é gerar frases em %s de uso diário autêntico (%s), com tradução natural para %s (%s).

REGRAS DE QUALIDADE:
%s
FORMATO DA RESPOSTA:
Responda SOMENTE com um objeto JSON válido, sem nenhum texto antes ou depois e sem blocos de código, exatamente neste formato:
{"frases":[{"phrase":"...","translation":"...","literal_translation":"...","tense":"...","grammar_note":"...","pronunciation_tip":"...","context_dialogue":"..."}]}

Significado de cada campo:
- phrase: a frase natural em %s
- translation: tradução idiomática em %s (%s)
- literal_translation: tradução literal palavra por palavra em %s (ou "" se não ajudar)
- tense: tempo verbal principal (%s)
- grammar_note: explicação curta (1 ou 2 frases) sobre a estrutura em %s, pensada para %s
- pronunciation_tip: dica de pronúncia prática para %s (ou "" se não foi pedida)
- context_dialogue: mini diálogo de 2 falas em %s usando a frase, no formato "A: ... B: ...", seguido na linha seguinte por "Tradução: A: ... B: ..." em %s`,
		langLower, lang.NativeName, langLower, native.SpeakerDemonym,
		langLower, lang.CountryContext, nativeLower, native.ShortName,
		rules.String(),
		langLower,
		nativeLower, native.ShortName,
		native.ShortName,
		tenseNames,
		langLower, native.SpeakerDemonym,
		native.SpeakerDemonym,
		langLower, native.ShortName,
	)

	colloquial := lang.ColloquialPromptOff
	if p.Colloquial {
		colloquial = lang.ColloquialPromptOn
	}
	pron := "NÃO (deixe pronunciation_tip vazio)"
	if p.Pronunciation {
		pron = "SIM"
	}

	levelOpt, ok := lang.FindLevel(p.Level)
	if !ok {
		levelOpt = defaultLevels[0]
	}
	tenseOpt, ok := lang.FindTense(p.Tense)
	if !ok {
		tenseOpt = lang.VerbTenses[0]
	}

	var extra strings.Builder
	if p.GrammarTopic != "" {
		if gt, ok := lang.FindGrammarTopic(p.GrammarTopic); ok {
			fmt.Fprintf(&extra, "\nFoco gramatical solicitado: %s — %s", gt.Name, gt.PromptHint)
		}
	}
	if len(p.ExcludePhrases) > 0 {
		quoted := make([]string, len(p.ExcludePhrases))
		for i, s := range p.ExcludePhrases {
			quoted[i] = fmt.Sprintf("%q", s)
		}
		fmt.Fprintf(&extra, "\nEvite repetir estas frases já presentes no baralho: %s.", strings.Join(quoted, ", "))
	}

	user = fmt.Sprintf(`Gere exatamente %d frases em %s (%s) para o tema: "%s".
Idioma da tradução e explicações: %s (%s).
Nível CEFR: %s (%s).
Tempo verbal solicitado: %s%s
Linguagem coloquial/falada do dia a dia: %s.
Incluir dica de pronúncia adaptada para %s: %s.
Responda apenas com o JSON no formato pedido, com exatamente %d itens em "frases".`,
		p.Count, langLower, lang.NativeName, p.Theme,
		native.Name, native.ShortName,
		levelOpt.ID, levelOpt.Hint,
		tenseOpt.Instruction, extra.String(),
		colloquial,
		native.SpeakerDemonym, pron,
		p.Count,
	)
	return system, user
}

var cardFields = []string{"phrase", "translation", "literal_translation", "tense", "grammar_note", "pronunciation_tip", "context_dialogue"}

// buildSchema devolve o JSON Schema da resposta. Para o llama.cpp local, fixamos também
// a quantidade de itens: a gramática obriga o modelo a gerar exatamente "count" frases.
func buildSchema(count int, exactCount bool) map[string]any {
	props := map[string]any{}
	for _, f := range cardFields {
		props[f] = map[string]any{"type": "string"}
	}
	items := map[string]any{
		"type":                 "object",
		"properties":           props,
		"required":             cardFields,
		"additionalProperties": false,
	}
	arr := map[string]any{"type": "array", "items": items}
	if exactCount {
		arr["minItems"] = count
		arr["maxItems"] = count
	}
	return map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"frases": arr},
		"required":             []string{"frases"},
		"additionalProperties": false,
	}
}

var (
	reThink = regexp.MustCompile(`(?is)<think(?:ing)?>.*?</think(?:ing)?>`)
	reFence = regexp.MustCompile("(?s)```(?:json|JSON)?\\s*(.*?)```")
)

// parseCards extrai os cartões do texto do modelo, tolerando sujeira comum:
// blocos de código, texto antes/depois, raciocínio <think> e respostas cortadas no meio.
func parseCards(text string) ([]Card, error) {
	text = reThink.ReplaceAllString(text, "")
	if m := reFence.FindStringSubmatch(text); m != nil && strings.ContainsAny(m[1], "{[") {
		text = m[1]
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, errors.New("o modelo devolveu uma resposta vazia")
	}

	start := strings.IndexAny(text, "{[")
	if start < 0 {
		return nil, errors.New("o modelo não devolveu JSON: " + truncate(text, 160))
	}
	raw := text[start:]

	var items []map[string]any
	if raw[0] == '[' {
		items = decodeArrayLenient([]byte(raw))
	} else {
		// Objeto: procura a primeira lista de objetos dentro dele.
		var obj map[string]json.RawMessage
		dec := json.NewDecoder(strings.NewReader(raw))
		if err := dec.Decode(&obj); err == nil {
			for _, key := range []string{"frases", "phrases", "cards", "flashcards", "items", "data"} {
				if v, ok := obj[key]; ok {
					items = decodeArrayLenient(v)
					break
				}
			}
			if items == nil {
				for _, v := range obj {
					if t := bytes.TrimSpace(v); len(t) > 0 && t[0] == '[' {
						items = decodeArrayLenient(t)
						if len(items) > 0 {
							break
						}
					}
				}
			}
			if items == nil {
				// Um único cartão solto.
				var single map[string]any
				if json.Unmarshal([]byte(raw[:dec.InputOffset()]), &single) == nil {
					items = []map[string]any{single}
				}
			}
		} else {
			// JSON cortado: recupera os itens completos depois de "frases": [
			if i := strings.Index(raw, "["); i >= 0 {
				items = decodeArrayLenient([]byte(raw[i:]))
			}
		}
	}

	var cards []Card
	seen := map[string]bool{}
	for _, it := range items {
		c := Card{
			Phrase:        pickString(it, "phrase", "target_phrase", "german_phrase", "english_phrase", "spanish_phrase", "french_phrase", "italian_phrase", "german", "frase", "de", "en", "es", "fr", "it", "deutsch", "english", "spanish", "french", "italian", "sentence"),
			Translation:   pickString(it, "translation", "pt_translation", "native_translation", "traducao", "tradução", "pt", "portuguese"),
			Literal:       pickString(it, "literal_translation", "literal"),
			Tense:         pickString(it, "tense", "tempo", "verb_tense", "zeitform"),
			Grammar:       pickString(it, "grammar_note", "grammar", "gramatica", "gramática", "explanation"),
			Pronunciation: pickString(it, "pronunciation_tip", "pronunciation", "pronuncia", "pronúncia"),
			Context:       pickString(it, "context_dialogue", "context", "dialogue", "dialogo", "diálogo"),
		}
		if c.Phrase == "" || c.Translation == "" {
			continue
		}
		key := strings.ToLower(c.Phrase)
		if seen[key] {
			continue
		}
		seen[key] = true
		if c.Tense == "" {
			c.Tense = "Geral"
		}
		cards = append(cards, c)
	}
	if len(cards) == 0 {
		return nil, errors.New("não encontrei frases válidas na resposta do modelo: " + truncate(text, 160))
	}
	return cards, nil
}

// decodeArrayLenient lê os elementos de uma lista JSON um a um e para no primeiro erro,
// mantendo o que já foi lido (útil quando a resposta foi cortada por limite de tokens).
func decodeArrayLenient(data []byte) []map[string]any {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return nil
	}
	if d, ok := tok.(json.Delim); !ok || d != '[' {
		return nil
	}
	var out []map[string]any
	for dec.More() {
		var v map[string]any
		if err := dec.Decode(&v); err != nil {
			break
		}
		out = append(out, v)
	}
	return out
}

func pickString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			switch t := v.(type) {
			case string:
				return strings.TrimSpace(t)
			case []any:
				var parts []string
				for _, x := range t {
					if s, ok := x.(string); ok {
						parts = append(parts, strings.TrimSpace(s))
					}
				}
				return strings.Join(parts, " ")
			}
		}
	}
	return ""
}
