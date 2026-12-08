// Funções puras de exportação (sem acesso à página), testáveis com Node.

export const LANGUAGE_META = {
    de: { tagName: 'Alemao', deckName: 'FlashLang - Alemão', fileSlug: 'alemao', name: 'Alemão' },
    en: { tagName: 'Ingles', deckName: 'FlashLang - Inglês', fileSlug: 'ingles', name: 'Inglês' },
    es: { tagName: 'Espanhol', deckName: 'FlashLang - Espanhol', fileSlug: 'espanhol', name: 'Espanhol' },
    fr: { tagName: 'Frances', deckName: 'FlashLang - Francês', fileSlug: 'frances', name: 'Francês' },
    it: { tagName: 'Italiano', deckName: 'FlashLang - Italiano', fileSlug: 'italiano', name: 'Italiano' },
};

export function escapeHtml(value) {
    return String(value ?? '')
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
}

// Texto do usuário → HTML seguro para o Anki, preservando quebras de linha.
function html(value) {
    return escapeHtml(value).replace(/\r?\n/g, '<br>');
}

export function cardPhrase(card) {
    return String(card?.phrase ?? card?.german ?? '');
}

export function cardTranslation(card) {
    return String(card?.translation ?? card?.pt ?? '');
}

export function cardLanguage(card) {
    const code = String(card?.language ?? 'de').toLowerCase().trim();
    return LANGUAGE_META[code] ? code : 'de';
}

// Etiquetas do Anki não podem ter espaços; "::" cria hierarquia (FlashLang::Idioma::...).
export function ankiTag(value) {
    return String(value ?? '')
        .normalize('NFC')
        .trim()
        .replace(/\s+/g, '_')
        .replace(/[;"]/g, '')
        .replace(/:{3,}/g, '::');
}

export function cardTags(card) {
    const langCode = cardLanguage(card);
    const meta = LANGUAGE_META[langCode];
    const tags = ['FlashLang', `FlashLang::Idioma::${meta.tagName}`];
    if (card?.themeTag) tags.push(`FlashLang::Tema::${ankiTag(card.themeTag)}`);
    if (card?.tense) tags.push(`FlashLang::Tempo::${ankiTag(card.tense)}`);
    if (card?.level) tags.push(`FlashLang::Nivel::${ankiTag(card.level)}`);
    if (card?.grammarTag) tags.push(`FlashLang::Gramatica::${ankiTag(card.grammarTag)}`);
    if (card?.legacyOrigin === 'FlashGerman') tags.push('FlashGerman');
    return tags.join(' ');
}

export function resolveDeckName(cards, options = {}) {
    if (options.deckName) return String(options.deckName);
    if (options.lang && LANGUAGE_META[options.lang]) return LANGUAGE_META[options.lang].deckName;
    const langs = new Set((cards || []).map((c) => cardLanguage(c)));
    if (langs.size === 1) {
        const [only] = langs;
        return LANGUAGE_META[only].deckName;
    }
    return 'FlashLang';
}

export function ankiCsvFilename(cards, scopeLang = '') {
    if (scopeLang && LANGUAGE_META[scopeLang]) {
        return `flashlang-${LANGUAGE_META[scopeLang].fileSlug}.csv`;
    }
    const langs = new Set((cards || []).map((c) => cardLanguage(c)));
    if (langs.size === 1) {
        const [only] = langs;
        return `flashlang-${LANGUAGE_META[only].fileSlug}.csv`;
    }
    return 'flashlang-todos.csv';
}

// Verso do cartão. As cores funcionam tanto no modo claro quanto no modo noturno do Anki:
// não fixamos a cor do texto principal e os blocos têm fundo claro próprio.
export function buildAnkiBack(card) {
    let back = '<div style="font-family: Arial, sans-serif; font-size: 16px; line-height: 1.45;">';
    back += `<div style="font-weight: bold; font-size: 18px; color: #059669; margin-bottom: 8px;">${html(cardTranslation(card))}</div>`;
    if (card.literal) {
        back += `<div style="font-size: 13px; color: #64748b; margin-bottom: 6px;">Literal: <i>${html(card.literal)}</i></div>`;
    }
    if (card.pronunciation) {
        back += `<div style="font-style: italic; color: #64748b; font-size: 13px; margin-bottom: 6px;">🗣️ ${html(card.pronunciation)}</div>`;
    }
    if (card.grammar) {
        back += `<div style="background: #fffbeb; border-left: 3px solid #f59e0b; padding: 6px 10px; font-size: 13px; color: #334155; margin-top: 8px; border-radius: 4px;"><b>💡 Gramática (${html(card.tense)}):</b> ${html(card.grammar)}</div>`;
    }
    if (card.context) {
        back += `<div style="margin-top: 8px; font-size: 13px; color: #334155; background: #f1f5f9; padding: 6px 10px; border-radius: 4px;"><b>💬 Contexto:</b> <i>${html(card.context)}</i></div>`;
    }
    back += '</div>';
    return back;
}

export function buildAnkiFront(card) {
    return html(cardPhrase(card));
}

// Campo CSV: entre aspas, com aspas internas duplicadas (padrão do Anki e do Excel).
export function csvField(value) {
    return '"' + String(value ?? '').replace(/\r?\n/g, '<br>').replace(/"/g, '""') + '"';
}

// CSV com cabeçalhos do Anki 2.1.54+: o Anki já detecta separador, baralho, HTML e etiquetas.
export function buildAnkiCsv(cards, options = {}) {
    const deckName = resolveDeckName(cards, options);
    const lines = [
        '#separator:Semicolon',
        '#html:true',
        `#deck:${deckName}`,
        '#tags column:3',
        '#columns:Frente;Verso;Etiquetas',
    ];
    for (const card of cards) {
        lines.push([buildAnkiFront(card), buildAnkiBack(card), cardTags(card)].map(csvField).join(';'));
    }
    // BOM UTF-8 para acentos (ä, ö, ü, ß, ñ, é, ç, ã) aparecerem certos em qualquer programa.
    return '\uFEFF' + lines.join('\n') + '\n';
}

// TSV para colar em planilhas ou em outros apps (sem quebras de linha nem tabs internas).
export function buildTsv(cards) {
    const clean = (v) => String(v ?? '').replace(/[\t\r\n]+/g, ' ');
    return cards
        .map((c) => [buildAnkiFront(c), buildAnkiBack(c), cardTags(c)].map(clean).join('\t'))
        .join('\n') + '\n';
}
