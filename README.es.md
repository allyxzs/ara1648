<p align="center"><img src="assets/demo.gif" alt="ARA 1648 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1648 logo" width="120"></p>

# ARA 1648 — Planificador de Experimentos Arduino

**Planifica cableado, pines y energía antes de tocar un cable — sin hardware.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1648/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1648 planifica experimentos con sensores estilo Arduino en papel: valida pines (digital D2–D13, PWM, analógico A0–A5, I2C compartido), detecta conflictos de pin, suma la corriente contra el presupuesto USB de 500 mA, estima autonomía de batería y nº de muestras, y lista los pasos de cableado.

- Mapa de pines de la protoboard; haz clic en una ficha para encender su pin
- Avisos de conflicto de pin, PWM e incompatibilidad analógico/digital
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo sin conexión determinística

## Interfaz

![ARA 1648](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar.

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

## Entrada de ejemplo

Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Ver [`exemplo/`](exemplo/)

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1648","porta":16480}` |
| GET | `/api/demo` | plan de la demo determinística |
| POST | `/api/plan` | planifica `{"board":"Uno","duration_min":60,"battery_mah":2000,"sensors":[{"name":"DHT22","pin":"D2","kind":"digital","current_ma":2.5,"sample_ms":2000}]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Plan en papel, no hoja de datos: la corriente real, las capacidades de pines y la seguridad eléctrica varían según placa y sensor. Consulta siempre la documentación oficial y nunca montes circuitos energizados más allá de tu formación. No sustituye los manuales de placa/sensor.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
