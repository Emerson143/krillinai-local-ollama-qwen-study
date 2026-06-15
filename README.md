# Tradutor de videos com IA

Este repositorio e um fork/experimento baseado no KrillinAI para testar um fluxo de traducao, legendagem e tentativa de dublagem de videos usando IA.

O objetivo principal foi aprender, validar o pipeline e entender os limites praticos entre uma demo funcionando e um resultado realmente publicavel.

## O que o projeto faz

- Baixa ou recebe um video local.
- Extrai o audio do video.
- Transcreve o audio com Whisper/Whisper.cpp.
- Traduz a legenda para portugues.
- Gera arquivos `.srt`.
- Renderiza video com legenda embutida.
- Tenta gerar dublagem via TTS.

## Status atual

O fluxo de legenda funciona, mas ainda precisa de ajustes para qualidade final.

Pontos que apareceram durante os testes:

- modelos leves, como Whisper `tiny`, erram bastante em audio real;
- se o idioma original for configurado errado, a transcricao fica muito pior;
- alguns `.srt` podem sair fora de ordem ou com timestamps sobrepostos;
- legenda bilingue pode ficar poluida quando renderizada direto no video;
- Edge TTS pode falhar com erro `403`;
- TTS local do Windows funciona, mas a qualidade e mais simples;
- dublagem automatica exige mais tempo, revisao e bons modelos.

## Aprendizados

Este projeto mostrou que usar IA local muda bastante a experiencia:

- reduz custo por execucao;
- da mais controle sobre o pipeline;
- depende bastante do hardware;
- exige mais ajustes manuais;
- modelos pequenos sao bons para validar o fluxo, mas nem sempre entregam qualidade final.

Para um resultado melhor, o ideal e:

1. transcrever com um modelo maior;
2. informar corretamente o idioma original;
3. traduzir com um modelo de texto melhor;
4. revisar a legenda antes de renderizar;
5. limpar timestamps e sobreposicoes;
6. so depois gerar video final ou dublagem.

## Requisitos

- Windows, Linux ou macOS
- Go
- FFmpeg
- yt-dlp
- Whisper.cpp ou outro transcritor suportado
- Chave de API se for usar modelos cloud
- Opcional: voz TTS local ou servico de TTS externo

Neste ambiente de teste foram usados:

- `ffmpeg`
- `ffprobe`
- `yt-dlp`
- `whisper.cpp`
- voz local do Windows `Microsoft Maria Desktop`

## Configuracao

Crie o arquivo de configuracao local a partir do exemplo:

```bash
cp config/config-example.toml config/config.toml
```

Depois edite `config/config.toml` com suas chaves e preferencias.

No Windows, se estiver usando PowerShell:

```powershell
Copy-Item config/config-example.toml config/config.toml
```

## Rodando o servidor

```bash
go run ./cmd/server
```

Depois acesse:

```text
http://127.0.0.1:8888
```

## Rodando a CLI

Gerar legendas:

```bash
go run ./cmd/cli subtitle "https://www.youtube.com/watch?v=VIDEO_ID" \
  --origin-lang fr \
  --target-lang pt \
  --workdir tasks/demo \
  --caption-source whisper
```

Gerar dublagem a partir de um `.srt`:

```bash
go run ./cmd/cli tts \
  --workdir tasks/demo \
  --input-srt tasks/demo/target_language_srt.srt \
  --line-mode target-only \
  --video tasks/demo/origin_video.mp4 \
  --voice "Microsoft Maria Desktop"
```

Renderizar video horizontal com legenda:

```bash
go run ./cmd/cli render-horizontal \
  --workdir tasks/demo \
  --video tasks/demo/origin_video.mp4 \
  --subtitle tasks/demo/target_language_srt.srt
```

## Saida dos arquivos

Os arquivos sao gerados dentro de:

```text
tasks/<id-da-tarefa>/
```

Arquivos comuns:

- `origin_video.mp4`: video original baixado ou copiado;
- `origin_audio.mp3`: audio extraido;
- `origin_language_srt.srt`: legenda no idioma original;
- `target_language_srt.srt`: legenda traduzida;
- `bilingual_srt.srt`: legenda bilingue;
- `video_with_tts.mp4`: video com audio TTS, quando a dublagem funciona;
- `output/*.mp4`: videos renderizados manualmente ou por etapas de composicao.

## Melhorando a qualidade

Para resultados melhores, prefira:

- Whisper `medium`, `large-v2` ou um servico cloud de transcricao;
- idioma original correto, por exemplo `fr` para frances;
- modelo de traducao melhor para revisar a legenda;
- legenda final somente em portugues para video horizontal;
- limpeza dos timestamps antes de renderizar;
- revisao humana em trechos tecnicos ou com fala rapida.

Um fluxo melhor para legenda seria:

```text
video original
-> transcricao no idioma original
-> traducao para portugues
-> revisao da legenda
-> limpeza de timestamps
-> renderizacao final
```

## Limitacoes conhecidas

- A qualidade depende muito do modelo usado.
- Modelos locais pequenos podem gerar transcricoes ruins.
- A traducao pode ficar literal se nao houver revisao.
- Timestamps podem precisar de limpeza.
- Dublagem TTS ainda nao esta com qualidade final.
- Edge TTS pode falhar dependendo da rede/servico.
- Voz local do Windows e util para testes, mas nao substitui uma dublagem profissional.

## Arquivos que nao devem subir

Evite versionar arquivos gerados ou sensiveis:

- `tasks/`
- `bin/`
- `models/`
- `uploads/`
- `app.log`
- `server.out.log`
- `server.err.log`
- `config/config.toml`
- chaves de API
- videos baixados

## Base do projeto

Este trabalho usa como base o projeto KrillinAI:

```text
https://github.com/KrillinAI/KrillinAI
```

Este fork tem foco em experimentacao, aprendizado e adaptacao do fluxo para traducao/legendagem em portugues.
