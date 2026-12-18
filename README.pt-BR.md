<p align="center"><img src="assets/demo.gif" alt="ARA 1648 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1648 logo" width="120"></p>

# ARA 1648 — Planejador de Experimentos Arduino

**Planeje fiação, pinos e energia antes de tocar num fio — sem hardware.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1648/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1648 planeja experimentos com sensores estilo Arduino no papel: valida pinos (digital D2–D13, PWM, analógico A0–A5, I2C compartilhado), detecta conflitos de pino, soma a corrente contra o orçamento USB de 500 mA, estima autonomia da bateria e nº de amostras, e lista os passos de fiação.

- Mapa de pinos da protoboard; clique num cartão para acender o pino
- Avisos de conflito de pino, PWM e incompatibilidade analógico/digital
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística

## Interface

![ARA 1648](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão.

```bash
./bin/ara1648 demo
./bin/ara1648 plan exemplo/experimento.json
./bin/ara1648 grafico assets/grafico.svg
./bin/ara1648 serve   # http://127.0.0.1:16480
make check
```

## Demo determinística

```text
ARA 1648 — Arduino Experiment Planner (demo, 2026-12-18)
- DHT22        D2   digital  2.5 mA  every 2000 ms  1800 samples
- soil probe   A0   analog  15.0 mA  every 5000 ms   720 samples
4 sensors · total 90.5 mA (board 45 + sensors 45.5) · battery ~22.1 h · USB ok
```

## Entrada de exemplo

Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Veja [`exemplo/`](exemplo/)

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1648","porta":16480}` |
| GET | `/api/demo` | plano da demo determinística |
| POST | `/api/plan` | planeja `{"board":"Uno","duration_min":60,"battery_mah":2000,"sensors":[{"name":"DHT22","pin":"D2","kind":"digital","current_ma":2.5,"sample_ms":2000}]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Plano no papel, não datasheet: corrente real, capacidades dos pinos e segurança elétrica variam por placa e sensor. Confira sempre a documentação oficial e nunca monte circuitos energizados além do seu treinamento. Não substitui os manuais da placa/sensor.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
