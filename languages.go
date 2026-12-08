package main

import "strings"

const (
	defaultTargetLanguage = "de"
	defaultNativeLanguage = "pt-BR"
)

// VerbTense representa um tempo ou modo verbal específico de um idioma alvo.
type VerbTense struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Label       string `json:"label"`
	Instruction string `json:"-"`
}

// GrammarTopic representa um foco gramatical típico de um idioma alvo.
type GrammarTopic struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Tag        string `json:"tag"`
	PromptHint string `json:"-"`
}

// ThemeOption representa um tema de situação cotidiana para a geração de frases.
type ThemeOption struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Prompt string `json:"prompt"`
	Tag    string `json:"tag"`
}

// LevelOption representa um nível CEFR disponível.
type LevelOption struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Subtitle string `json:"subtitle"`
	Hint     string `json:"-"`
}

// Language concentra todas as regras linguísticas, de voz, exportação e UI de um idioma alvo.
type Language struct {
	Code                string         `json:"code"`
	ShortCode           string         `json:"short_code"`
	Name                string         `json:"name"`
	NativeName          string         `json:"native_name"`
	Flag                string         `json:"flag"`
	TagName             string         `json:"tag_name"`
	DeckName            string         `json:"deck_name"`
	FileSlug            string         `json:"file_slug"`
	TTSLang             string         `json:"tts_lang"`
	TTSFallbacks        []string       `json:"tts_fallbacks,omitempty"`
	Subtitle            string         `json:"subtitle"`
	ColloquialLabel     string         `json:"colloquial_label"`
	ColloquialPromptOn  string         `json:"-"`
	ColloquialPromptOff string         `json:"-"`
	CustomThemeExample  string         `json:"custom_theme_example"`
	Farewell            string         `json:"farewell"`
	CountryContext      string         `json:"-"`
	QualityRules        []string       `json:"-"`
	GrammarFocusSummary string         `json:"-"`
	PronunciationFocus  string         `json:"-"`
	Levels              []LevelOption  `json:"levels"`
	VerbTenses          []VerbTense    `json:"verb_tenses"`
	GrammarTopics       []GrammarTopic `json:"grammar_topics"`
	Themes              []ThemeOption  `json:"themes"`
}

// NativeLanguage descreve o idioma de tradução e explicações (PT-BR na v2; expansível).
type NativeLanguage struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	ShortName      string `json:"short_name"`
	Flag           string `json:"flag"`
	SpeakerDemonym string `json:"-"`
	Enabled        bool   `json:"enabled"`
}

var defaultLevels = []LevelOption{
	{ID: "A1-A2", Label: "A1 - A2", Subtitle: "Iniciante", Hint: "frases curtas e vocabulário básico"},
	{ID: "B1-B2", Label: "B1 - B2", Subtitle: "Intermediário", Hint: "frases de tamanho médio, conectivos e vocabulário do cotidiano"},
	{ID: "C1", Label: "C1", Subtitle: "Avançado", Hint: "estruturas complexas, expressões idiomáticas e vocabulário rico"},
}

var supportedNativeLanguages = []NativeLanguage{
	{
		Code:           "pt-BR",
		Name:           "Português (Brasil)",
		ShortName:      "PT-BR",
		Flag:           "🇧🇷",
		SpeakerDemonym: "brasileiros",
		Enabled:        true,
	},
	{
		Code:           "en",
		Name:           "English (em breve)",
		ShortName:      "EN",
		Flag:           "🇺🇸",
		SpeakerDemonym: "falantes de inglês",
		Enabled:        false,
	},
}

var supportedLanguages = []Language{
	{
		Code:                "de",
		ShortCode:           "DE",
		Name:                "Alemão",
		NativeName:          "Deutsch",
		Flag:                "🇩🇪",
		TagName:             "Alemao",
		DeckName:            "FlashLang - Alemão",
		FileSlug:            "alemao",
		TTSLang:             "de-DE",
		TTSFallbacks:        []string{"de-AT", "de-CH"},
		Subtitle:            "Gere frases reais com gramática contextualizada para o cotidiano em alemão.",
		ColloquialLabel:     "Umgangssprache",
		ColloquialPromptOn:  "SIM (use reduções e expressões faladas reais, como hab', 's, mal, halt, eben)",
		ColloquialPromptOff: "NÃO (use o alemão padrão, sem reduções)",
		CustomThemeExample:  "Ex.: Entrevista de emprego na Alemanha, feira livre...",
		Farewell:            "Bis bald! 👋",
		CountryContext:      "na Alemanha, Áustria ou Suíça",
		QualityRules: []string{
			`Perfekt: use o passado falado natural (ex.: "Ich hab' das schon gemacht", "Bist du gut angekommen?").`,
			`Konjunktiv II: use a linguagem educada de pedidos e hipóteses (ex.: "Ich hätte gerne einen Kaffee", "Könntest du mir kurz helfen?").`,
			`O alemão precisa estar 100% correto (ortografia, declinação, uso de ß, ä, ö, ü).`,
		},
		GrammarFocusSummary: "casos (Nominativ, Akkusativ, Dativ, Genitiv), gênero dos substantivos (der/die/das), verbos separáveis, ordem das palavras (posição do verbo) e preposições",
		PronunciationFocus:  "sons difíceis como ch (ich/ach), r gutural, vogais com trema (ä, ö, ü), z/ts, s inicial sonoro e sílaba tônica",
		Levels:              defaultLevels,
		VerbTenses: []VerbTense{
			{ID: "mixed", Name: "Misturado", Label: "🔀 Misturado (vários tempos)", Instruction: "Misture tempos verbais do dia a dia (Präsens, Perfekt e Konjunktiv II)."},
			{ID: "praesens", Name: "Präsens", Label: "🟢 Präsens (presente falado e ações frequentes)", Instruction: "Apenas no tempo PRÄSENS (presente)."},
			{ID: "perfekt", Name: "Perfekt", Label: "🟡 Perfekt (passado falado do dia a dia)", Instruction: "Apenas no tempo PERFEKT (passado falado comum)."},
			{ID: "praeteritum", Name: "Präteritum", Label: "📖 Präteritum (passado narrativo, modais, sein/haben)", Instruction: "Apenas no tempo PRÄTERITUM (passado escrito/narrativo; no dia a dia, principalmente com sein, haben e verbos modais)."},
			{ID: "futur", Name: "Futur I", Label: "🔵 Futur I (futuro e intenções)", Instruction: "Apenas no tempo FUTUR I (futuro)."},
			{ID: "konjunktiv2", Name: "Konjunktiv II", Label: "🟣 Konjunktiv II (pedidos educados e hipóteses)", Instruction: "Apenas no modo KONJUNKTIV II (cortesia, desejos, hipóteses)."},
		},
		GrammarTopics: []GrammarTopic{
			{ID: "cases", Name: "Casos (Nominativ, Akkusativ, Dativ, Genitiv)", Tag: "Casos", PromptHint: "Foque no uso prático dos casos gramaticais (Nominativ, Akkusativ, Dativ ou Genitiv) com artigos e preposições, destacando por que cada caso foi usado."},
			{ID: "gender", Name: "Gênero dos substantivos (der/die/das)", Tag: "Genero", PromptHint: "Inclua substantivos cotidianos úteis destacando o artigo definido/indefinido (der, die, das) e padrões de gênero na explicação."},
			{ID: "separable_verbs", Name: "Verbos separáveis (trennbare Verben)", Tag: "Verbos_Separaveis", PromptHint: "Use verbos separáveis comuns (ex.: aufmachen, einkaufen, mitkommen, anrufen) e explique o deslocamento do prefixo."},
			{ID: "word_order", Name: "Ordem das palavras (V2 e subordinadas)", Tag: "Ordem_Palavras", PromptHint: "Explore a ordem das palavras em alemão (verbo na posição 2, inversão após advérbios e verbo no final com weil/dass/wenn)."},
		},
		Themes: []ThemeOption{
			{Key: "supermercado", Label: "🛒 Einkauf & Supermarkt (Supermercado)", Prompt: "Einkauf & Supermarkt: compras no supermercado, padaria, caixa, devolução de garrafas (Pfand)", Tag: "Supermercado"},
			{Key: "restaurante", Label: "☕ Café & Restaurant (Restaurante e Café)", Prompt: "Café & Restaurant: pedir comida e bebida, reservar mesa, pedir a conta, gorjeta", Tag: "Restaurante"},
			{Key: "medico", Label: "👨‍⚕️ Arzt & Gesundheit (Médico e Farmácia)", Prompt: "Arzt & Gesundheit: marcar consulta, descrever sintomas, farmácia (Apotheke), atestado (Krankschreibung)", Tag: "Medico"},
			{Key: "viagem", Label: "🚆 Unterwegs & Reise (Viagem e Transporte)", Prompt: "Unterwegs & Reise: ônibus, trem (Deutsche Bahn), atrasos, passagens, aeroporto, pedir direções", Tag: "Viagem"},
			{Key: "trabalho", Label: "💼 Arbeit & Büro (Trabalho e Escritório)", Prompt: "Arbeit & Büro: reuniões, e-mails, colegas, pedir ajuda, prazos no escritório", Tag: "Trabalho"},
			{Key: "aluguel", Label: "🏡 Wohnung & Nachbarn (Aluguel e Vizinhos)", Prompt: "Wohnung & Nachbarn: aluguel, proprietário (Vermieter), vizinhos, lixo e reciclagem, consertos", Tag: "Aluguel"},
			{Key: "burocracia", Label: "🏛️ Bürgeramt & Behörden (Burocracia e Documentos)", Prompt: "Bürgeramt & Behörden: registro de endereço (Anmeldung), documentos, agendamentos, formulários", Tag: "Burocracia"},
			{Key: "escola", Label: "🎓 Schule & Studium (Escola e Estudos)", Prompt: "Schule & Studium: aulas, curso de idiomas, provas, professores, biblioteca e trabalhos", Tag: "Escola"},
			{Key: "telefone", Label: "📞 Telefon & Termine (Telefone e Atendimento)", Prompt: "Telefon & Termine: ligações telefônicas, marcar ou remarcar compromissos, atendimento ao cliente, recados", Tag: "Telefone"},
			{Key: "emergencia", Label: "🚨 Notfall & Hilfe (Emergência e Imprevistos)", Prompt: "Notfall & Hilfe: pedir ajuda urgente, perder documentos ou chaves, polícia, pronto-socorro, imprevistos", Tag: "Emergencia"},
			{Key: "lazer", Label: "🍻 Freizeit & Freunde (Lazer e Amigos)", Prompt: "Freizeit & Freunde: combinar programas, bares, esportes, conversa leve com amigos", Tag: "Lazer"},
			{Key: "smalltalk", Label: "💬 Smalltalk & Floskeln (Expressões do Dia a Dia)", Prompt: "Smalltalk & Floskeln: expressões prontas, reações, gírias leves e frases feitas do dia a dia", Tag: "Smalltalk"},
			{Key: "custom", Label: "✨ Tema personalizado…", Prompt: "", Tag: "Personalizado"},
		},
	},
	{
		Code:                "en",
		ShortCode:           "EN",
		Name:                "Inglês",
		NativeName:          "English",
		Flag:                "🇺🇸",
		TagName:             "Ingles",
		DeckName:            "FlashLang - Inglês",
		FileSlug:            "ingles",
		TTSLang:             "en-US",
		TTSFallbacks:        []string{"en-GB", "en-AU", "en-CA"},
		Subtitle:            "Gere frases reais com gramática contextualizada para o cotidiano em inglês.",
		ColloquialLabel:     "Inglês falado e contrações",
		ColloquialPromptOn:  "SIM (use contrações e expressões faladas autênticas, como I've, don't, gonna, wanna, grab a coffee, figure out)",
		ColloquialPromptOff: "NÃO (use inglês padrão neutro, claro e sem gírias)",
		CustomThemeExample:  "Ex.: Entrevista de emprego em inglês, imigração no aeroporto...",
		Farewell:            "See you soon! 👋",
		CountryContext:      "nos Estados Unidos, Reino Unido ou em contextos internacionais",
		QualityRules: []string{
			`Evite "portuglish" e traduções literais do português (use "ask a question" e não "make a question"; use "there are" em vez de "have").`,
			`Use colocações naturais e phrasal verbs reais do cotidiano falado.`,
			`O inglês precisa estar 100% correto (ortografia, auxiliares do/does/did, contrações e pontuação).`,
		},
		GrammarFocusSummary: "phrasal verbs, preposições (in/on/at/for/since), artigos (a/an/the), ordem dos adjetivos, Present Perfect vs. Past Simple e verbos modais",
		PronunciationFocus:  "sons difíceis como TH (vozeado e surdo), R retroflexo, vogais curtas vs. longas (ship/sheep), redução de vogais (schwa) e terminação -ed",
		Levels:              defaultLevels,
		VerbTenses: []VerbTense{
			{ID: "mixed", Name: "Misturado", Label: "🔀 Misturado (vários tempos)", Instruction: "Misture tempos verbais comuns do dia a dia (Present Simple, Past Simple, Present Perfect e Future)."},
			{ID: "present_simple", Name: "Present Simple", Label: "🟢 Present Simple (rotinas, fatos e opiniões)", Instruction: "Apenas no tempo PRESENT SIMPLE (rotinas, hábitos, fatos gerais)."},
			{ID: "present_continuous", Name: "Present Continuous", Label: "🟠 Present Continuous (agora e planos próximos)", Instruction: "Apenas no tempo PRESENT CONTINUOUS (ações em andamento agora ou planos já combinados)."},
			{ID: "past_simple", Name: "Past Simple", Label: "🟡 Past Simple (passado concluído)", Instruction: "Apenas no tempo PAST SIMPLE (ações concluídas em um momento específico do passado)."},
			{ID: "present_perfect", Name: "Present Perfect", Label: "🟣 Present Perfect (experiências e conexão com o agora)", Instruction: "Apenas no tempo PRESENT PERFECT (have/has + particípio: experiências, ações recentes ou com efeito no presente)."},
			{ID: "future", Name: "Future (will / going to)", Label: "🔵 Future will / going to (planos e decisões)", Instruction: "Apenas no tempo FUTURE usando will ou going to (planos, decisões espontâneas e previsões)."},
			{ID: "conditionals", Name: "Conditionals", Label: "✨ Conditionals (hipóteses e pedidos educados)", Instruction: "Apenas com CONDITIONALS (orações condicionais com if, would, could para hipóteses, sugestões e pedidos educados)."},
		},
		GrammarTopics: []GrammarTopic{
			{ID: "phrasal_verbs", Name: "Phrasal verbs", Tag: "Phrasal_Verbs", PromptHint: "Incorpore phrasal verbs muito usados no dia a dia (ex.: figure out, run out of, pick up, look into) e explique o sentido e se são separáveis."},
			{ID: "prepositions", Name: "Preposições (in, on, at, for, since)", Tag: "Preposicoes", PromptHint: "Foque no uso natural de preposições que confundem brasileiros (in, on, at, for, since, to, by) e explique a diferença."},
			{ID: "articles", Name: "Artigos (a, an, the e sem artigo)", Tag: "Artigos", PromptHint: "Destaque o uso de a/an, the e casos sem artigo (zero article), especialmente onde difere do português."},
			{ID: "adjective_order", Name: "Ordem dos adjetivos", Tag: "Ordem_Adjetivos", PromptHint: "Use frases naturais com adjetivos antes do substantivo (inclusive combinações de 2 adjetivos) explicando a ordem em inglês."},
			{ID: "present_perfect_vs_past", Name: "Present Perfect vs. Past Simple", Tag: "Present_Perfect_vs_Past", PromptHint: "Foque no contraste entre Present Perfect e Past Simple, explicando claramente por que o tempo escolhido foi usado."},
		},
		Themes: []ThemeOption{
			{Key: "supermercado", Label: "🛒 Grocery & Shopping (Supermercado)", Prompt: "Grocery & Shopping: compras no supermercado, padaria, caixa, descontos, perguntar onde fica um produto", Tag: "Supermercado"},
			{Key: "restaurante", Label: "☕ Café & Restaurant (Restaurante e Café)", Prompt: "Café & Restaurant: pedir comida e café, restrições alimentares, reservar mesa, pedir a conta e gorjeta", Tag: "Restaurante"},
			{Key: "medico", Label: "👨‍⚕️ Doctor & Pharmacy (Médico e Farmácia)", Prompt: "Doctor & Pharmacy: marcar consulta, descrever sintomas, comprar remédios na farmácia, seguro saúde", Tag: "Medico"},
			{Key: "viagem", Label: "✈️ Travel & Transit (Viagem e Transporte)", Prompt: "Travel & Transit: aeroporto, imigração, hotel, metrô, ônibus, atrasos e pedir direções", Tag: "Viagem"},
			{Key: "trabalho", Label: "💼 Work & Office (Trabalho e Reuniões)", Prompt: "Work & Office: reuniões, calls remotas, e-mails, prazos, alinhamentos e conversas com colegas", Tag: "Trabalho"},
			{Key: "aluguel", Label: "🏡 Renting & Neighbors (Aluguel e Moradia)", Prompt: "Renting & Neighbors: alugar imóvel, falar com o proprietário (landlord), manutenção, contas e vizinhos", Tag: "Aluguel"},
			{Key: "burocracia", Label: "🏛️ Bureaucracy & Services (Burocracia e Documentos)", Prompt: "Bureaucracy & Services: banco, abrir conta, documentos, formulários, agendamentos e correios", Tag: "Burocracia"},
			{Key: "escola", Label: "🎓 School & Studies (Escola e Estudos)", Prompt: "School & Studies: aulas, faculdade, apresentações, prazos de entrega, tirar dúvidas com professores", Tag: "Escola"},
			{Key: "telefone", Label: "📞 Phone & Support (Telefone e Atendimento)", Prompt: "Phone & Support: ligações, remarcar horários, suporte ao cliente, deixar recado e soletrar dados", Tag: "Telefone"},
			{Key: "emergencia", Label: "🚨 Emergencies & Help (Emergência e Imprevistos)", Prompt: "Emergencies & Help: pedir ajuda imediata, cartão bloqueado, documento perdido, pronto-socorro e imprevistos", Tag: "Emergencia"},
			{Key: "lazer", Label: "🍻 Friends & Hangouts (Lazer e Amigos)", Prompt: "Friends & Hangouts: combinar saídas, bares, filmes, esportes e papo descontraído com amigos", Tag: "Lazer"},
			{Key: "smalltalk", Label: "💬 Small Talk & Expressions (Expressões do Dia a Dia)", Prompt: "Small Talk & Expressions: expressões prontas, reações naturais, frases feitas e conversa de elevador", Tag: "Smalltalk"},
			{Key: "custom", Label: "✨ Tema personalizado…", Prompt: "", Tag: "Personalizado"},
		},
	},
	{
		Code:                "es",
		ShortCode:           "ES",
		Name:                "Espanhol",
		NativeName:          "Español",
		Flag:                "🇪🇸",
		TagName:             "Espanhol",
		DeckName:            "FlashLang - Espanhol",
		FileSlug:            "espanhol",
		TTSLang:             "es-ES",
		TTSFallbacks:        []string{"es-MX", "es-419", "es-AR", "es-US"},
		Subtitle:            "Gere frases reais com gramática contextualizada para o cotidiano em espanhol.",
		ColloquialLabel:     "Español coloquial",
		ColloquialPromptOn:  "SIM (use expressões naturais do cotidiano falado, como oye, vale, qué tal, porfa, venga, claro que sí)",
		ColloquialPromptOff: "NÃO (use espanhol padrão neutro, claro e sem gírias)",
		CustomThemeExample:  "Ex.: Entrevista de emprego em espanhol, feira de rua em Madri...",
		Farewell:            "¡Hasta pronto! 👋",
		CountryContext:      "na Espanha ou na América Latina",
		QualityRules: []string{
			`Evite "portunhol" e falsos cognatos sem explicação; use construções genuinamente hispânicas.`,
			`Use pontuação correta do espanhol, incluindo sinais de abertura ¿ e ¡, acentos gráficos e a letra ñ.`,
			`Prefira um espanhol natural e amplamente compreendido, deixando claro quando uma expressão é mais típica de uma região.`,
		},
		GrammarFocusSummary: "ser vs. estar, subjuntivo, por vs. para, gênero e concordância (inclusive heterogenéricos), verbos reflexivos e falsos cognatos com o português",
		PronunciationFocus:  "sons como J/G forte, R/RR vibrante, LL/Y, B/V, Z/C, acento tônico e diferença para vogais do português",
		Levels:              defaultLevels,
		VerbTenses: []VerbTense{
			{ID: "mixed", Name: "Misturado", Label: "🔀 Misturado (vários tempos)", Instruction: "Misture tempos verbais do dia a dia (Presente, Pretérito Perfecto, Pretérito Indefinido e Futuro)."},
			{ID: "presente", Name: "Presente", Label: "🟢 Presente (dia a dia e hábitos)", Instruction: "Apenas no tempo PRESENTE de indicativo."},
			{ID: "preterito_perfecto", Name: "Pretérito Perfecto", Label: "🟡 Pretérito Perfecto (passado recente: he hecho)", Instruction: "Apenas no tempo PRETÉRITO PERFECTO COMPUESTO (haber no presente + particípio, ex.: he comido, has visto)."},
			{ID: "preterito_indefinido", Name: "Pretérito Indefinido", Label: "📖 Pretérito Indefinido (passado pontual: hice, fui)", Instruction: "Apenas no tempo PRETÉRITO INDEFINIDO (passado simples concluído, ex.: fui, compré, dijiste)."},
			{ID: "futuro", Name: "Futuro", Label: "🔵 Futuro (ir a + infinitivo / futuro simple)", Instruction: "Apenas no tempo FUTURO (futuro simple ou perífrase ir a + infinitivo, conforme soar mais natural)."},
			{ID: "subjuntivo_presente", Name: "Subjuntivo Presente", Label: "🟣 Subjuntivo Presente (desejos, dúvidas, pedidos)", Instruction: "Apenas usando SUBJUNTIVO PRESENTE em contextos naturais do dia a dia (espero que, ojalá, quiero que, para que)."},
			{ID: "condicional", Name: "Condicional", Label: "✨ Condicional (cortesia, hipóteses e sugestões)", Instruction: "Apenas no tempo CONDICIONAL (cortesia, sugestões e hipóteses, ex.: me gustaría, podrías, debería)."},
		},
		GrammarTopics: []GrammarTopic{
			{ID: "ser_estar", Name: "Ser vs. Estar", Tag: "Ser_Estar", PromptHint: "Foque no contraste prático entre SER e ESTAR em espanhol, especialmente onde difere do português (localização, estados, características)."},
			{ID: "subjuntivo", Name: "Subjuntivo no cotidiano", Tag: "Subjuntivo", PromptHint: "Use o modo subjuntivo em expressões cotidianas (desejos, recomendações, dúvidas, emoções) explicando o gatilho que exige o subjuntivo."},
			{ID: "por_para", Name: "Por vs. Para", Tag: "Por_Para", PromptHint: "Construa frases naturais destacando a escolha entre POR e PARA (causa, meio, prazo, finalidade, destinatário)."},
			{ID: "genero_concordancia", Name: "Gênero e concordância", Tag: "Genero_Concordancia", PromptHint: "Inclua substantivos e adjetivos com atenção a gênero e concordância, dando preferência a heterogenéricos que enganam brasileiros (el viaje, la leche, el puente, la nariz)."},
			{ID: "reflexivos", Name: "Verbos reflexivos e pronomes", Tag: "Verbos_Reflexivos", PromptHint: "Use verbos reflexivos e pronominais frequentes (quedarse, llevarse, darse cuenta, ponerse, acostarse) explicando o papel do pronome."},
		},
		Themes: []ThemeOption{
			{Key: "supermercado", Label: "🛒 Supermercado y compras (Supermercado)", Prompt: "Supermercado y compras: compras no supermercado, padaria, feira, caixa, sacola e pagamento", Tag: "Supermercado"},
			{Key: "restaurante", Label: "☕ Café y restaurante (Restaurante e Café)", Prompt: "Café y restaurante: pedir comida e tapas, café, reservar mesa, pedir a conta e recomendações", Tag: "Restaurante"},
			{Key: "medico", Label: "👨‍⚕️ Médico y farmacia (Médico e Farmácia)", Prompt: "Médico y farmacia: marcar consulta, descrever sintomas, pedir remédio na farmácia, receita", Tag: "Medico"},
			{Key: "viagem", Label: "🚆 Transporte y viajes (Viagem e Transporte)", Prompt: "Transporte y viajes: metrô, ônibus, trem, aeroporto, hotel, comprar passagens e pedir direções", Tag: "Viagem"},
			{Key: "trabalho", Label: "💼 Trabajo y oficina (Trabalho e Escritório)", Prompt: "Trabajo y oficina: reuniões, colegas, e-mails, prazos, entrevistas e organização do dia", Tag: "Trabalho"},
			{Key: "aluguel", Label: "🏡 Alquiler y vecinos (Aluguel e Vizinhos)", Prompt: "Alquiler y vecinos: alugar apartamento, falar com o proprietário, contratos, consertos e vizinhos", Tag: "Aluguel"},
			{Key: "burocracia", Label: "🏛️ Trámites y documentos (Burocracia e Documentos)", Prompt: "Trámites y documentos: registro local, documentos de residência, banco, agendamentos e formulários", Tag: "Burocracia"},
			{Key: "escola", Label: "🎓 Escuela y estudios (Escola e Estudos)", Prompt: "Escuela y estudios: aulas, universidade, trabalhos em grupo, biblioteca e conversas com professores", Tag: "Escola"},
			{Key: "telefone", Label: "📞 Teléfono y atención (Telefone e Atendimento)", Prompt: "Teléfono y atención: ligações telefônicas, agendar ou remarcar horários, suporte e recados", Tag: "Telefone"},
			{Key: "emergencia", Label: "🚨 Emergencias y ayuda (Emergência e Imprevistos)", Prompt: "Emergencias y ayuda: pedir socorro, documento perdido, farmácia de plantão, polícia e imprevistos", Tag: "Emergencia"},
			{Key: "lazer", Label: "🍻 Ocio y amigos (Lazer e Amigos)", Prompt: "Ocio y amigos: combinar saídas, bares, cinema, esportes e bate-papo leve com amigos", Tag: "Lazer"},
			{Key: "smalltalk", Label: "💬 Expresiones cotidianas (Dia a Dia e Reações)", Prompt: "Expresiones cotidianas: frases prontas, reações naturais, concordar, discordar e conversa espontânea", Tag: "Smalltalk"},
			{Key: "custom", Label: "✨ Tema personalizado…", Prompt: "", Tag: "Personalizado"},
		},
	},
	{
		Code:                "fr",
		ShortCode:           "FR",
		Name:                "Francês",
		NativeName:          "Français",
		Flag:                "🇫🇷",
		TagName:             "Frances",
		DeckName:            "FlashLang - Francês",
		FileSlug:            "frances",
		TTSLang:             "fr-FR",
		TTSFallbacks:        []string{"fr-CA", "fr-BE", "fr-CH"},
		Subtitle:            "Gere frases reais com gramática contextualizada para o cotidiano em francês.",
		ColloquialLabel:     "Français parlé",
		ColloquialPromptOn:  "SIM (use o francês falado cotidiano natural, como on no lugar de nous, c'est, du coup, ben, pas de souci, mantendo ortografia clara)",
		ColloquialPromptOff: "NÃO (use francês padrão claro, com ne...pas completo e sem gírias)",
		CustomThemeExample:  "Ex.: Padaria (boulangerie) em Paris, entrevista de trabalho em francês...",
		Farewell:            "À bientôt ! 👋",
		CountryContext:      "na França ou em países francófonos",
		QualityRules: []string{
			`Use o registro real do francês falado (atenção à diferença entre tu e vous conforme o contexto social).`,
			`O francês precisa estar 100% correto (acentos é, è, ê, ç, œ, elisões como l', j', c', qu' e concordância do particípio).`,
			`Quando usar expressões típicas do francês falado, explique brevemente na nota gramatical.`,
		},
		GrammarFocusSummary: "gênero e concordância, artigos partitivos (du, de la, de l', des), negação (ne...pas), verbos pronominais, auxiliares avoir/être e pronomes y/en",
		PronunciationFocus:  "R uvular francês, diferença entre U e OU, vogais nasais (an/en, in, on), letras finais mudas e liaisons obrigatórias",
		Levels:              defaultLevels,
		VerbTenses: []VerbTense{
			{ID: "mixed", Name: "Misturado", Label: "🔀 Misturado (vários tempos)", Instruction: "Misture tempos verbais do dia a dia (Présent, Passé Composé, Imparfait e Futur)."},
			{ID: "present", Name: "Présent", Label: "🟢 Présent (presente do dia a dia)", Instruction: "Apenas no tempo PRÉSENT de l'indicatif."},
			{ID: "passe_compose", Name: "Passé Composé", Label: "🟡 Passé Composé (passado falado comum)", Instruction: "Apenas no tempo PASSÉ COMPOSÉ (com auxiliar avoir ou être)."},
			{ID: "imparfait", Name: "Imparfait", Label: "📖 Imparfait (hábitos no passado e descrições)", Instruction: "Apenas no tempo IMPARFAIT (hábitos passados, descrições de contexto e situações contínuas)."},
			{ID: "futur_simple", Name: "Futur Simple", Label: "🔵 Futur Simple (futuro e planos)", Instruction: "Apenas no tempo FUTUR SIMPLE."},
			{ID: "conditionnel", Name: "Conditionnel", Label: "🟣 Conditionnel (cortesia: je voudrais, hipóteses)", Instruction: "Apenas no modo CONDITIONNEL PRÉSENT (pedidos educados como je voudrais / pourriez-vous, sugestões e hipóteses)."},
			{ID: "subjonctif_present", Name: "Subjonctif Présent", Label: "✨ Subjonctif Présent (il faut que, desejos)", Instruction: "Apenas usando SUBJONCTIF PRÉSENT em construções naturais (il faut que, je veux que, bien que, avant que)."},
		},
		GrammarTopics: []GrammarTopic{
			{ID: "gender_agreement", Name: "Gênero e concordância", Tag: "Genero_Concordancia", PromptHint: "Destaque o gênero dos substantivos e a concordância de artigos, adjetivos ou particípios em francês."},
			{ID: "partitive_articles", Name: "Artigos partitivos (du, de la, de l', des)", Tag: "Artigos_Partitivos", PromptHint: "Use artigos partitivos (du, de la, de l', des e a redução para de/d' na negação) em situações reais e explique a escolha."},
			{ID: "negation", Name: "Negação (ne...pas, ne...plus, ne...jamais)", Tag: "Negacao", PromptHint: "Explore estruturas negativas do francês (ne...pas, ne...plus, ne...jamais, ne...rien), mencionando também como soam na fala."},
			{ID: "pronominal_verbs", Name: "Verbos pronominais (se lever, s'appeler...)", Tag: "Verbos_Pronominais", PromptHint: "Use verbos pronominais cotidianos (se dépêcher, s'inquiéter, se débrouiller, se tromper) explicando o pronome reflexivo e o auxiliar être no passado."},
		},
		Themes: []ThemeOption{
			{Key: "supermercado", Label: "🛒 Supermarché et courses (Supermercado)", Prompt: "Supermarché et courses: compras no supermercado, padaria (boulangerie), feira, caixa e pagamento", Tag: "Supermercado"},
			{Key: "restaurante", Label: "☕ Café et restaurant (Restaurante e Café)", Prompt: "Café et restaurant: pedir café e comida, menu do dia, reservar mesa, pedir a conta (l'addition)", Tag: "Restaurante"},
			{Key: "medico", Label: "👨‍⚕️ Médecin et pharmacie (Médico e Farmácia)", Prompt: "Médecin et pharmacie: marcar consulta, descrever sintomas, farmácia, receita (ordonnance)", Tag: "Medico"},
			{Key: "viagem", Label: "🚆 Transports et voyage (Viagem e Transporte)", Prompt: "Transports et voyage: metrô, trem (SNCF/TGV), bilhetes, atrasos, hotel e pedir direções", Tag: "Viagem"},
			{Key: "trabalho", Label: "💼 Travail et bureau (Trabalho e Escritório)", Prompt: "Travail et bureau: reuniões, colegas, e-mails, prazos, pausas para café e pedidos no escritório", Tag: "Trabalho"},
			{Key: "aluguel", Label: "🏡 Logement et voisins (Aluguel e Vizinhos)", Prompt: "Logement et voisins: aluguel (loyer), proprietário, contrato (bail), reparos e convivência com vizinhos", Tag: "Aluguel"},
			{Key: "burocracia", Label: "🏛️ Démarches administratives (Burocracia)", Prompt: "Démarches administratives: prefeitura (mairie), documentos, banco, agendamentos e formulários", Tag: "Burocracia"},
			{Key: "escola", Label: "🎓 École et études (Escola e Estudos)", Prompt: "École et études: aulas, universidade, provas, biblioteca, professores e trabalhos", Tag: "Escola"},
			{Key: "telefone", Label: "📞 Téléphone et services (Telefone e Atendimento)", Prompt: "Téléphone et services: ligações, marcar ou remarcar compromissos, atendimento ao cliente e recados", Tag: "Telefone"},
			{Key: "emergencia", Label: "🚨 Urgences et aide (Emergência e Imprevistos)", Prompt: "Urgences et aide: pedir ajuda urgente, perda de documentos ou cartão, pronto-socorro e imprevistos", Tag: "Emergencia"},
			{Key: "lazer", Label: "🍻 Loisirs et amis (Lazer e Amigos)", Prompt: "Loisirs et amis: combinar programas, cinema, bares, esportes e conversa descontraída com amigos", Tag: "Lazer"},
			{Key: "smalltalk", Label: "💬 Expressions du quotidien (Dia a Dia)", Prompt: "Expressions du quotidien: reações espontâneas, frases feitas, conversa leve e expressões idiomáticas comuns", Tag: "Smalltalk"},
			{Key: "custom", Label: "✨ Tema personalizado…", Prompt: "", Tag: "Personalizado"},
		},
	},
	{
		Code:                "it",
		ShortCode:           "IT",
		Name:                "Italiano",
		NativeName:          "Italiano",
		Flag:                "🇮🇹",
		TagName:             "Italiano",
		DeckName:            "FlashLang - Italiano",
		FileSlug:            "italiano",
		TTSLang:             "it-IT",
		TTSFallbacks:        []string{"it-CH"},
		Subtitle:            "Gere frases reais com gramática contextualizada para o cotidiano em italiano.",
		ColloquialLabel:     "Italiano parlato",
		ColloquialPromptOn:  "SIM (use expressões naturais do italiano falado, como dai, allora, guarda, senti, magari, un attimo, figurati)",
		ColloquialPromptOff: "NÃO (use italiano padrão claro, sem interjeições coloquiais)",
		CustomThemeExample:  "Ex.: Pedir gelato em Roma, entrevista de trabalho em Milão...",
		Farewell:            "A presto! 👋",
		CountryContext:      "na Itália",
		QualityRules: []string{
			`Use o italiano autêntico do cotidiano (atenção ao uso de tu vs. Lei em situações formais).`,
			`Evite "italianizar" palavras do português e explique eventuais falsos cognatos (ex.: salire, guardare, caldo, freddo, bravo).`,
			`O italiano precisa estar 100% correto (consoantes duplas, acentos è/é/à/ò/ù, elisões como l', un', c'è e preposições articuladas).`,
		},
		GrammarFocusSummary: "essere vs. avere e stare, gênero e artigos (il/lo/la/l'/i/gli/le), preposições articuladas (al/nel/sul/del/dal), verbos reflexivos e pronomes (ci, ne)",
		PronunciationFocus:  "consoantes duplas bem marcadas (doppie), C e G antes de e/i vs. ch/gh, encontros GLI, GN, SC+e/i e vogais abertas/fechadas",
		Levels:              defaultLevels,
		VerbTenses: []VerbTense{
			{ID: "mixed", Name: "Misturado", Label: "🔀 Misturado (vários tempos)", Instruction: "Misture tempos verbais do dia a dia (Presente, Passato Prossimo, Imperfetto e Condizionale)."},
			{ID: "presente", Name: "Presente", Label: "🟢 Presente (dia a dia e hábitos)", Instruction: "Apenas no tempo PRESENTE indicativo."},
			{ID: "passato_prossimo", Name: "Passato Prossimo", Label: "🟡 Passato Prossimo (passado falado comum)", Instruction: "Apenas no tempo PASSATO PROSSIMO (com auxiliar avere ou essere)."},
			{ID: "imperfetto", Name: "Imperfetto", Label: "📖 Imperfetto (hábitos no passado e contexto)", Instruction: "Apenas no tempo IMPERFETTO (hábitos no passado, descrições e ações contínuas)."},
			{ID: "futuro_semplice", Name: "Futuro Semplice", Label: "🔵 Futuro Semplice (planos e suposições)", Instruction: "Apenas no tempo FUTURO SEMPLICE."},
			{ID: "condizionale", Name: "Condizionale", Label: "🟣 Condizionale (cortesia: vorrei, potrebbe)", Instruction: "Apenas no modo CONDIZIONALE presente (pedidos educados como vorrei / potrebbe, sugestões e hipóteses)."},
			{ID: "congiuntivo_presente", Name: "Congiuntivo Presente", Label: "✨ Congiuntivo Presente (opiniões: penso che)", Instruction: "Apenas usando CONGIUNTIVO PRESENTE em construções naturais (penso che, credo che, spero che, bisogna che)."},
		},
		GrammarTopics: []GrammarTopic{
			{ID: "essere_avere", Name: "Essere vs. Avere / Stare", Tag: "Essere_Avere", PromptHint: "Foque na escolha entre ESSERE, AVERE e STARE (incluindo auxiliares no passado e expressões cotidianas como stare + gerundio)."},
			{ID: "gender_articles", Name: "Gênero e artigos (il, lo, la, l', gli)", Tag: "Artigos_Genero", PromptHint: "Use substantivos variados destacando a escolha dos artigos italianos (il, lo, la, l', i, gli, le; un, uno, una, un') e a formação do plural."},
			{ID: "articulated_prepositions", Name: "Preposições articuladas (al, nel, sul, del)", Tag: "Preposicoes_Articuladas", PromptHint: "Explore preposições articuladas (al, alla, nel, nella, sul, del, dal) explicando a combinação preposição + artigo."},
			{ID: "reflexive_verbs", Name: "Verbos reflexivos e pronomes", Tag: "Verbos_Reflexivos", PromptHint: "Use verbos reflexivos e pronominais comuns (svegliarsi, trovarsi, accorgersi, sbrigarsi, mettersi) destacando o pronome e o auxiliar essere."},
		},
		Themes: []ThemeOption{
			{Key: "supermercado", Label: "🛒 Supermercato e spesa (Supermercado)", Prompt: "Supermercato e spesa: compras no supermercado, feira, padaria, caixa, sacola e pagamento", Tag: "Supermercado"},
			{Key: "restaurante", Label: "☕ Bar e ristorante (Restaurante e Café)", Prompt: "Bar e ristorante: pedir espresso no balcão, pedir comida, reservar mesa, coperto e pedir a conta", Tag: "Restaurante"},
			{Key: "medico", Label: "👨‍⚕️ Medico e farmacia (Médico e Farmácia)", Prompt: "Medico e farmacia: marcar consulta, descrever sintomas, farmácia, receita médica", Tag: "Medico"},
			{Key: "viagem", Label: "🚆 Trasporti e viaggi (Viagem e Transporte)", Prompt: "Trasporti e viaggi: trem (Trenitalia/Italo), validar bilhete, atrasos, metrô, hotel e pedir direções", Tag: "Viagem"},
			{Key: "trabalho", Label: "💼 Lavoro e ufficio (Trabalho e Escritório)", Prompt: "Lavoro e ufficio: reuniões, colegas, e-mails, prazos, pedidos e organização no trabalho", Tag: "Trabalho"},
			{Key: "aluguel", Label: "🏡 Affitto e vicini (Aluguel e Vizinhos)", Prompt: "Affitto e vicini: alugar apartamento, falar com o proprietário, contas, manutenção e vizinhos", Tag: "Aluguel"},
			{Key: "burocracia", Label: "🏛️ Burocrazia e documenti (Burocracia)", Prompt: "Burocrazia e documenti: comune, codice fiscale, documentos, correios (poste) e agendamentos", Tag: "Burocracia"},
			{Key: "escola", Label: "🎓 Scuola e studio (Escola e Estudos)", Prompt: "Scuola e studio: aulas, universidade, exames, biblioteca, professores e colegas de estudo", Tag: "Escola"},
			{Key: "telefone", Label: "📞 Telefono e assistenza (Telefone e Atendimento)", Prompt: "Telefono e assistenza: ligações telefônicas, marcar ou remarcar compromissos, suporte e recados", Tag: "Telefone"},
			{Key: "emergencia", Label: "🚨 Emergenze e aiuto (Emergência e Imprevistos)", Prompt: "Emergenze e aiuto: pedir ajuda urgente, documento perdido, farmácia de plantão, pronto-socorro e imprevistos", Tag: "Emergencia"},
			{Key: "lazer", Label: "🍻 Tempo libero e amici (Lazer e Amigos)", Prompt: "Tempo libero e amici: aperitivo, combinar saídas, esportes, viagens de fim de semana e papo com amigos", Tag: "Lazer"},
			{Key: "smalltalk", Label: "💬 Espressioni quotidiane (Dia a Dia)", Prompt: "Espressioni quotidiane: reações naturais, frases feitas, conversa leve e expressões típicas do cotidiano", Tag: "Smalltalk"},
			{Key: "custom", Label: "✨ Tema personalizado…", Prompt: "", Tag: "Personalizado"},
		},
	},
}

func AllLanguages() []Language {
	out := make([]Language, len(supportedLanguages))
	copy(out, supportedLanguages)
	return out
}

func AllNativeLanguages() []NativeLanguage {
	out := make([]NativeLanguage, len(supportedNativeLanguages))
	copy(out, supportedNativeLanguages)
	return out
}

func GetLanguage(code string) (Language, bool) {
	code = strings.ToLower(strings.TrimSpace(code))
	for _, l := range supportedLanguages {
		if l.Code == code {
			return l, true
		}
	}
	return Language{}, false
}

func GetLanguageOrDefault(code string) Language {
	if l, ok := GetLanguage(code); ok {
		return l
	}
	l, _ := GetLanguage(defaultTargetLanguage)
	return l
}

func IsValidLanguage(code string) bool {
	_, ok := GetLanguage(code)
	return ok
}

func GetNativeLanguage(code string) (NativeLanguage, bool) {
	code = strings.TrimSpace(code)
	for _, nl := range supportedNativeLanguages {
		if strings.EqualFold(nl.Code, code) && nl.Enabled {
			return nl, true
		}
	}
	return NativeLanguage{}, false
}

func GetNativeLanguageOrDefault(code string) NativeLanguage {
	if nl, ok := GetNativeLanguage(code); ok {
		return nl
	}
	nl, _ := GetNativeLanguage(defaultNativeLanguage)
	return nl
}

func (l Language) FindTense(id string) (VerbTense, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, t := range l.VerbTenses {
		if t.ID == id {
			return t, true
		}
	}
	return VerbTense{}, false
}

func (l Language) FindGrammarTopic(id string) (GrammarTopic, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, g := range l.GrammarTopics {
		if g.ID == id {
			return g, true
		}
	}
	return GrammarTopic{}, false
}

func (l Language) FindLevel(id string) (LevelOption, bool) {
	for _, lv := range l.Levels {
		if lv.ID == id {
			return lv, true
		}
	}
	return LevelOption{}, false
}

// SpecificTenseNames devolve a lista legível de tempos verbais (sem "mixed"), para o prompt.
func (l Language) SpecificTenseNames() string {
	var names []string
	for _, t := range l.VerbTenses {
		if t.ID == "mixed" {
			continue
		}
		names = append(names, t.Name)
	}
	if len(names) == 0 {
		return ""
	}
	if len(names) == 1 {
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " ou " + names[len(names)-1]
}
