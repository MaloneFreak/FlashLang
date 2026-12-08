// Teste da exportação para o Anki: node tools/web/test/anki.test.mjs
import assert from 'node:assert/strict';
import { ankiCsvFilename, buildAnkiCsv, buildTsv, cardTags, escapeHtml } from '../../../web/anki.js';

// Parser CSV mínimo (aspas duplas, ; como separador) para conferir a ida e volta.
function parseCsvLine(line) {
    const out = []; let cur = ''; let q = false;
    for (let i = 0; i < line.length; i++) {
        const ch = line[i];
        if (q) {
            if (ch === '"' && line[i + 1] === '"') { cur += '"'; i++; }
            else if (ch === '"') q = false;
            else cur += ch;
        } else if (ch === '"') q = true;
        else if (ch === ';') { out.push(cur); cur = ''; }
        else cur += ch;
    }
    out.push(cur);
    return out;
}

// 1) Cartão em inglês (v2)
const enCard = {
    language: 'en',
    phrase: 'Could I grab a "coffee; to go" please? <b>',
    translation: 'Posso pegar um "café; para viagem", por favor?',
    literal: '',
    tense: 'Conditionals',
    grammar: 'Linha 1\nLinha 2',
    pronunciation: 'kud ai greb a KÓ-fi',
    context: 'A: Anything else? B: Could I grab a coffee to go, please?',
    themeTag: 'Restaurante',
    grammarTag: 'Phrasal_Verbs',
    level: 'A1-A2',
};

const enCsv = buildAnkiCsv([enCard]);
assert.ok(enCsv.startsWith('\uFEFF#separator:Semicolon\n#html:true\n#deck:FlashLang - Inglês\n#tags column:3\n'));
const enDataLines = enCsv.replace('\uFEFF', '').trim().split('\n').filter((l) => !l.startsWith('#'));
assert.equal(enDataLines.length, 1, 'uma linha por cartão (sem quebras soltas)');
const fields = parseCsvLine(enDataLines[0]);
assert.equal(fields.length, 3);
assert.equal(fields[0], escapeHtml(enCard.phrase));
assert.ok(fields[1].includes('Linha 1<br>Linha 2'));
assert.ok(fields[1].includes('style="'), 'HTML do verso preservado');
assert.equal(
    fields[2],
    'FlashLang FlashLang::Idioma::Ingles FlashLang::Tema::Restaurante FlashLang::Tempo::Conditionals FlashLang::Nivel::A1-A2 FlashLang::Gramatica::Phrasal_Verbs',
);
assert.equal(ankiCsvFilename([enCard]), 'flashlang-ingles.csv');

// 2) Compatibilidade com cartão legado migrado do FlashGerman (campos german/pt + legacyOrigin)
const legacyCard = {
    german: 'Ich hätte gern ein Brötchen.',
    pt: 'Eu queria um pãozinho.',
    tense: 'Konjunktiv II',
    themeTag: 'Feira livre aos sábados',
    level: 'A1-A2',
    legacyOrigin: 'FlashGerman',
};
assert.equal(
    cardTags(legacyCard),
    'FlashLang FlashLang::Idioma::Alemao FlashLang::Tema::Feira_livre_aos_sábados FlashLang::Tempo::Konjunktiv_II FlashLang::Nivel::A1-A2 FlashGerman',
);
const deCsv = buildAnkiCsv([legacyCard]);
assert.ok(deCsv.includes('#deck:FlashLang - Alemão\n'));
assert.equal(ankiCsvFilename([legacyCard]), 'flashlang-alemao.csv');

// 3) Todos os 5 idiomas geram etiquetas e nomes de arquivo corretos
const expectedLangs = [
    ['de', 'Alemao', 'flashlang-alemao.csv'],
    ['en', 'Ingles', 'flashlang-ingles.csv'],
    ['es', 'Espanhol', 'flashlang-espanhol.csv'],
    ['fr', 'Frances', 'flashlang-frances.csv'],
    ['it', 'Italiano', 'flashlang-italiano.csv'],
];
for (const [code, tag, file] of expectedLangs) {
    const c = { language: code, phrase: 'Teste', translation: 'Teste', themeTag: 'Supermercado', tense: 'Presente', level: 'B1-B2' };
    assert.ok(cardTags(c).includes(`FlashLang::Idioma::${tag}`), `etiqueta de idioma faltou para ${code}`);
    assert.equal(ankiCsvFilename([c]), file);
}

// 4) Exportação combinada de vários idiomas usa deck geral FlashLang e flashlang-todos.csv
const mixedCsv = buildAnkiCsv([enCard, legacyCard]);
assert.ok(mixedCsv.includes('#deck:FlashLang\n'));
assert.equal(ankiCsvFilename([enCard, legacyCard]), 'flashlang-todos.csv');

// 5) TSV
const tsv = buildTsv([enCard, legacyCard]);
assert.equal(tsv.trim().split('\n').length, 2);
assert.equal(tsv.split('\n')[0].split('\t').length, 3);
console.log('anki.js: todos os testes passaram');
