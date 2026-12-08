<p align="center">
  <img src="assets/icon-256.png" width="96" alt="FlashLang">
</p>

<h1 align="center">FlashLang</h1>

<p align="center">
  Gerador multilíngue de frases <b>reais do dia a dia</b> em <b>Alemão, Inglês, Espanhol, Francês e Italiano</b>,<br>
  com tradução natural para o português do Brasil, explicação gramatical, dica de pronúncia e diálogo de contexto, prontas para importar no <b>Anki</b>.
</p>

<p align="center">
  <sub>Antes chamado <b>FlashGerman</b>, agora <b>FlashLang</b> (v2, multilíngue). Baralhos antigos em alemão são migrados automaticamente sem perder nenhum cartão.</sub>
</p>

<p align="center">
  <a href="../../releases/latest"><b>⬇️ Baixar a versão mais recente</b></a>
</p>

![Gerador de frases](docs/screenshots/4-gerador.png)

## Idiomas suportados (v2)

| Idioma alvo | Código | Tempos verbais / modos | Focos gramaticais | Exemplos |
|---|---|---|---|---|
| 🇩🇪 **Alemão** (*Deutsch*) | `de` | Präsens, Perfekt, Präteritum, Futur I, Konjunktiv II | Casos (Nominativ/Akkusativ/Dativ/Genitiv), gênero *der/die/das*, verbos separáveis, ordem das palavras | [4 exemplos](docs/exemplos/alemao.md) |
| 🇺🇸 **Inglês** (*English*) | `en` | Present Simple, Present Continuous, Past Simple, Present Perfect, Future (*will / going to*), Conditionals | Phrasal verbs, preposições, artigos *a/an/the*, ordem dos adjetivos, Present Perfect vs. Past Simple | [4 exemplos](docs/exemplos/ingles.md) |
| 🇪🇸 **Espanhol** (*Español*) | `es` | Presente, Pretérito Perfecto, Pretérito Indefinido, Futuro, Subjuntivo Presente, Condicional | *Ser/estar*, subjuntivo, *por/para*, gênero e concordância, verbos reflexivos | [4 exemplos](docs/exemplos/espanhol.md) |
| 🇫🇷 **Francês** (*Français*) | `fr` | Présent, Passé Composé, Imparfait, Futur Simple, Conditionnel, Subjonctif Présent | Gênero e concordância, artigos partitivos, negação *ne…pas*, verbos pronominais | [4 exemplos](docs/exemplos/frances.md) |
| 🇮🇹 **Italiano** (*Italiano*) | `it` | Presente, Passato Prossimo, Imperfetto, Futuro Semplice, Condizionale, Congiuntivo Presente | *Essere/avere/stare*, gênero e artigos, preposições articuladas, verbos reflexivos | [4 exemplos](docs/exemplos/italiano.md) |

**Idioma nativo na v2:** 🇧🇷 Português do Brasil (`pt-BR`). A arquitetura já está preparada para adicionar outros idiomas nativos (como inglês) em versões futuras.

## O que ele faz

- Gera frases por **idioma**, **tema** (supermercado, restaurante, médico, viagem, trabalho, aluguel, burocracia, escola, telefone, emergência, lazer, expressões do dia a dia ou tema livre), **tempo verbal**, **foco gramatical opcional** e **nível CEFR** (`A1-A2`, `B1-B2`, `C1`).
- Evita repetir frases que você já tem no baralho daquele idioma.
- Cada cartão traz: frase natural no idioma alvo, tradução idiomática em PT-BR, tradução literal, explicação gramatical pensada para brasileiros, dica de pronúncia e um mini diálogo de contexto com tradução.
- Mostra os cartões com efeito de "virar", lê a frase e o diálogo em voz alta usando a voz do idioma correspondente (`de-DE`, `en-US`, `es-ES`, `fr-FR`, `it-IT`), permite editar, filtrar por idioma ou ver todos juntos.
- Exporta um **CSV pronto para o Anki** (o Anki já reconhece separador, baralho, HTML e etiquetas) ou copia em TSV para outros apps de flashcards.
- Cada idioma tem seu próprio baralho salvo automaticamente em `data/decks/<idioma>.json`.

## Como usar

1. Baixe o arquivo do seu sistema na [página de downloads](../../releases/latest):

   | Sistema | Arquivo |
   |---|---|
   | **Windows** (a maioria dos PCs) | `FlashLang-windows-x64.zip` |
   | Windows em ARM (Snapdragon) | `FlashLang-windows-arm64.zip` |
   | **Mac** com chip Apple (M1, M2, M3, M4…) | `FlashLang-macos-apple-silicon.zip` |
   | Mac com Intel | `FlashLang-macos-intel.zip` |
   | Linux (x64 / ARM64) | `FlashLang-linux-x64.tar.gz` / `FlashLang-linux-arm64.tar.gz` |

2. Extraia e abra o **FlashLang**. Não precisa instalar nada: é um único arquivo de ~8 MB.
3. Na primeira vez, escolha como a IA vai funcionar (veja abaixo). Depois escolha o idioma e gere as frases.

O app abre numa janela própria do seu navegador padrão (Chrome, Edge, Brave...), usando o seu perfil normal: nada de telas de boas-vindas nem pedidos de login. Se o seu navegador padrão for o Firefox ou o Safari, abre numa aba. Fechou a janela, fechou o app.

> **Windows:** se aparecer "O Windows protegeu o computador", clique em **Mais informações → Executar assim mesmo**. O aviso aparece com qualquer programa novo sem certificado de assinatura (que é pago).
>
> **macOS:** na primeira vez, clique com o botão direito no app e escolha **Abrir**. Se o macOS disser que não pode verificar o desenvolvedor, vá em **Ajustes do Sistema → Privacidade e Segurança** e clique em **Abrir Mesmo Assim**. Se aparecer "o app está danificado", rode no Terminal: `xattr -cr /caminho/para/FlashLang.app`.

## Atualizando do FlashGerman v1 para o FlashLang v2

- **Nada se perde:** na primeira abertura, o FlashLang detecta automaticamente seu baralho antigo (`data/deck.json`) e o converte para o baralho de alemão (`data/decks/de.json`), preservando um backup em `data/deck.v1.bak.json`.
- No macOS e em instalações que usavam a pasta do sistema (`~/Library/Application Support/FlashGerman` ou `%APPDATA%\FlashGerman`), a configuração e o baralho são copiados automaticamente para `FlashLang`.
- No modo portátil (Windows/Linux), basta copiar a sua pasta `data` antiga para o lado do novo executável `FlashLang`.
- **Compatibilidade de etiquetas no Anki:** cartões migrados do FlashGerman v1 recebem as novas etiquetas `FlashLang::Idioma::Alemao` **e** mantêm a etiqueta `FlashGerman`, para não quebrar baralhos filtrados antigos no Anki. Cartões novos usam apenas o padrão `FlashLang::*`.

## Escolhendo a IA

![Escolha da IA](docs/screenshots/1-escolha.png)

### Opção 1: API (online)

![Provedores de API](docs/screenshots/2-apis.png)

Cole uma chave de API e escolha o modelo. A lista de modelos vem **direto do provedor**, então está sempre atualizada; o app já seleciona o mais indicado para a tarefa.

| Provedor | Custo | Onde criar a chave |
|---|---|---|
| Google Gemini | Plano gratuito com limites (modelos "Flash") | [aistudio.google.com/apikey](https://aistudio.google.com/apikey) |
| Groq | Plano gratuito com limites | [console.groq.com/keys](https://console.groq.com/keys) |
| OpenRouter | Vários modelos `:free` gratuitos | [openrouter.ai/keys](https://openrouter.ai/keys) |
| Mistral AI | Plano gratuito "Experiment" | [console.mistral.ai/api-keys](https://console.mistral.ai/api-keys) |
| Cerebras | Plano gratuito com limites | [cloud.cerebras.ai](https://cloud.cerebras.ai/) |
| OpenAI | Pago por uso | [platform.openai.com/api-keys](https://platform.openai.com/api-keys) |
| Anthropic (Claude) | Pago por uso | [platform.claude.com/settings/keys](https://platform.claude.com/settings/keys) |
| Ollama / LM Studio | Grátis, roda no seu PC | Basta estar aberto |
| Qualquer API compatível com OpenAI | Depende | Informe o endereço `/v1` |

Planos gratuitos e limites mudam com frequência; confira no site de cada provedor. **Dica:** se não sabe por onde começar, use o **Google Gemini**.

### Opção 2: IA no computador (offline, um clique)

![IA local](docs/screenshots/3-ia-local.png)

O app baixa sozinho o motor [llama.cpp](https://github.com/ggml-org/llama.cpp) e um modelo gratuito da família **Gemma** (Google, licença Apache 2.0) do Hugging Face:

| Modelo | Download | RAM recomendada | Para quem |
|---|---|---|---|
| Leve | ~3 GB | 6 GB | Computadores simples |
| **Recomendado** | ~5 GB | 8 GB | A maioria |
| Mais qualidade | ~7 GB | 16 GB | PCs com bastante memória ou placa de vídeo |

- O download continua de onde parou se for interrompido e o arquivo é conferido (SHA-256) no final.
- Em Windows e Linux há a opção de usar a **placa de vídeo** (Vulkan). No Mac com chip Apple a aceleração já vem ligada.
- Sem placa de vídeo, gerar 8 frases leva de 1 a 5 minutos. Modelos locais pequenos erram um pouco mais que as APIs; revise os cartões.
- Avançado: dá para baixar qualquer outro modelo GGUF do Hugging Face informando `usuario/repositorio`.

A lista de modelos recomendados fica no arquivo [`catalog.json`](catalog.json). O app busca a versão mais nova desse arquivo aqui no GitHub ao abrir, então as recomendações podem ser atualizadas sem lançar uma nova versão do programa.

## Importando no Anki

1. Selecione o idioma desejado (ou **Todos**) e clique em **Baixar .CSV** (`flashlang-ingles.csv`, `flashlang-alemao.csv`, `flashlang-espanhol.csv`, `flashlang-frances.csv`, `flashlang-italiano.csv` ou `flashlang-todos.csv`).
2. No Anki (2.1.54 ou mais novo): **Arquivo → Importar** (`Ctrl + Shift + I` / `Cmd + Shift + I`) e escolha o arquivo.
3. Confira o tipo de nota **Básico** e clique em importar. O cabeçalho do CSV já configura automaticamente:
   - Separador: ponto e vírgula (`;`)
   - HTML habilitado
   - Baralho sugerido: `FlashLang - Alemão`, `FlashLang - Inglês`, `FlashLang - Espanhol`, `FlashLang - Francês`, `FlashLang - Italiano` (ou `FlashLang` quando misturado)
   - Coluna 3 como etiquetas

As etiquetas seguem a hierarquia do Anki:

- `FlashLang`
- `FlashLang::Idioma::Ingles` (`Alemao`, `Espanhol`, `Frances`, `Italiano`)
- `FlashLang::Tema::Supermercado`
- `FlashLang::Tempo::Present_Perfect`
- `FlashLang::Nivel::A1-A2`
- `FlashLang::Gramatica::Phrasal_Verbs` *(quando um foco gramatical foi escolhido)*

## Privacidade e arquivos

- Tudo fica na pasta **`data`**, ao lado do programa (no macOS, em `~/Library/Application Support/FlashLang`; no Windows fora do modo portátil, em `%APPDATA%\FlashLang`): configurações, chaves de API, baralhos em `data/decks/`, motor e modelos.
- Também é possível apontar outra pasta com `--data-dir` ou com a variável `FLASHLANG_DATA` (com fallback para `FLASHGERMAN_DATA`).
- As chaves de API ficam só no seu computador e só são enviadas ao provedor escolhido. **Não compartilhe a pasta `data`.**
- O programa só aceita conexões do próprio computador (`127.0.0.1`), com um token secreto por sessão.
- Para desinstalar, apague a pasta do programa (e a pasta `data`).

## Problemas comuns

| Sintoma | Solução |
|---|---|
| "A chave de API foi recusada" | Copie a chave de novo, inteira. Algumas chaves levam alguns minutos para ativar. |
| "Limite de uso atingido (429)" | O plano gratuito tem limite por minuto/dia. Espere, gere menos frases por vez ou troque de provedor. |
| A IA local fecha ao iniciar | Pode faltar memória. Tente o modelo **Leve** ou desmarque a opção de GPU. Detalhes em `data/logs/llama-server.log`. |
| Abre numa aba em vez de janela | Normal quando o navegador padrão não é baseado em Chromium (Firefox, Safari). Funciona igual. |
| As configurações somem a cada abertura | Extraia o .zip antes de abrir. Aberto direto de dentro do .zip, o Windows roda o app numa pasta temporária (o app detecta isso e salva os dados em `%APPDATA%\FlashLang`). |
| A voz não fala o idioma escolhido | Instale o pacote de idioma/voz desejado (`de-DE`, `en-US`, `es-ES`, `fr-FR`, `it-IT`) nas configurações de fala do sistema operacional. |

Logs do app: `data/logs/app.log`.

---

## Para desenvolvedores

O FlashLang é um servidor local em **Go** (só biblioteca padrão, sem dependências) com a interface em HTML/JS embutida no executável.

```
main.go          início, instância única, encerramento
app.go           estado do app e ciclo de vida da janela
languages.go     definição dos idiomas (tempos verbais, gramática, temas, TTS, Anki)
config.go        configuração e baralhos separados por idioma (+ migração da v1)
paths.go         pasta de dados portátil/sistema e migração FlashGerman -> FlashLang
server.go        rotas HTTP /api e arquivos da interface
providers.go     APIs (formato OpenAI e Anthropic), streaming, lista de modelos
prompt.go        prompt parametrizado por idioma, JSON Schema e leitura tolerante
jobs.go          gerações em segundo plano com progresso e cancelamento
local.go         IA local: baixa o llama.cpp e o modelo, controla o llama-server
download.go      downloads com retomada, SHA-256 e extração zip/tar.gz
window.go        abre a janela "modo aplicativo" no navegador padrão
platform_*.go    detalhes de cada sistema (RAM, disco, processos)
catalog.json     provedores sugeridos, modelos locais e motor (atualizável remotamente)
web/             interface (index.html, app.js, anki.js, CSS e fontes locais)
tools/web/       gera o CSS do Tailwind e copia fontes/ícones (Node)
scripts/build.sh compila e empacota para todos os sistemas
docs/exemplos/   4 cartões revisados de exemplo para cada idioma
```

Rodar em modo desenvolvimento (precisa do [Go](https://go.dev/dl/) 1.24+):

```bash
go run .                 # abre a janela
go run . --no-window     # só o servidor; mostra o endereço
go test -race ./...      # testes (inclui llama-server, provedores falsos, prompts e migração)
node tools/web/test/anki.test.mjs
```

Alterou classes do Tailwind no `index.html`/`app.js`? Gere o CSS de novo:

```bash
cd tools/web && npm install && npm run build
```

Publicar uma versão nova: edite o arquivo [`VERSION`](VERSION) (por exemplo `v2.0.0`), faça commit e push na `main`. O GitHub Actions roda os testes, compila para todos os sistemas e cria a página de downloads sozinho. Também dá para disparar em **Actions → Release → Run workflow**.

## Créditos e licenças

- Código do FlashLang: [MIT](LICENSE).
- Motor de IA local: [llama.cpp](https://github.com/ggml-org/llama.cpp) (MIT), baixado na primeira utilização.
- Modelos sugeridos: [Gemma](https://ai.google.dev/gemma) (Apache 2.0), em versões GGUF publicadas pela [Unsloth](https://huggingface.co/unsloth) no Hugging Face.
- Ícones: [Font Awesome Free](https://fontawesome.com/license/free) (CC BY 4.0 / SIL OFL). Fontes: Outfit e Plus Jakarta Sans (SIL OFL), via Fontsource.
- Estilos: [Tailwind CSS](https://tailwindcss.com) (MIT).
