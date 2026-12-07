# IoT Distributed System

> Sistema distribuído de monitoramento e telemetria de sensores IoT desenvolvido em Go. A solução é composta por um simulador concorrente de sensores, uma API REST com persistência em SQLite e um dashboard web interativo para visualização das leituras em tempo real.

## Tech Stack

<div align="center">

[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![SQLite](https://img.shields.io/badge/SQLite-07405E?style=for-the-badge&logo=sqlite&logoColor=white)](https://sqlite.org)
[![HTML5](https://img.shields.io/badge/HTML5-E34F26?style=for-the-badge&logo=html5&logoColor=white)](https://mozilla.org)
[![JavaScript](https://img.shields.io/badge/JavaScript-F7DF1E?style=for-the-badge&logo=javascript&logoColor=black)](https://developer.mozilla.org/docs/Web/JavaScript)
[![Chart.js](https://img.shields.io/badge/Chart.js-FF6384?style=for-the-badge&logo=chartdotjs&logoColor=white)](https://chartjs.org)

</div>

## Componentes do Sistema

| Componente | Caminho | Stack | Descrição |
| :--- | :--- | :--- | :--- |
| **Simulador IoT** | `cmd/simulator/` | Go (`Goroutines`, `net/http`) | Gera leituras periódicas concorrentes para 4 tipos de sensores e envia via `HTTP POST` |
| **API REST** | `cmd/api/` | Go (`net/http`) | Recebe e valida payloads JSON, persiste leituras no SQLite, expõe endpoints de consulta e serve o front-end |
| **Persistência** | `internal/database/` | Go (`database/sql`, `modernc.org/sqlite`) | Gerencia a inicialização do banco `iot.db`, criação de schema, inserções e consultas |
| **Dashboard Web** | `web/` | HTML5, CSS3, JS, Chart.js | Consome a API periodicamente para exibir cards de última leitura, gráficos temporais e histórico |

## Funcionalidades

- Simulação concorrente de quatro sensores distintos utilizando **Goroutines** e **Tickers** independentes:
  - **Temperatura (`T010`):** valores numéricos em °C
  - **Umidade (`T011`):** valores percentuais (%)
  - **Luminosidade (`T012`):** intensidade luminosa em lux
  - **Movimento (`T013`):** detecção binária (`1` para detectado, `0` para ausente)
- Serialização de leituras em JSON seguindo o padrão ISO 8601 em UTC (`2025-01-18T14:32:55Z`)
- Tratamento de falhas de comunicação no simulador e encerramento (*Graceful Shutdown*) via `Ctrl+C` (`SIGINT`)
- Persistência local em banco de dados **SQLite**
- Dashboard web com atualização automática a cada 3 segundos, gráficos de evolução temporal e listagem recente

## Arquitetura

A aplicação segue uma arquitetura desacoplada baseada em comunicação HTTP/REST:

```text
iot-distributed-system/
├── cmd/
│   ├── api/            # Servidor HTTP (porta 8080) e roteamento de endpoints
│   └── simulator/      # Cliente produtor de telemetria concorrente
├── internal/
│   ├── database/       # Camada de acesso e inicialização do SQLite (iot.db)
│   └── models/         # Contrato de dados compartilhado (struct Sensor)
└── web/                # Aplicação front-end estática (HTML/JS/Chart.js)
```

1. O **Simulador** dispara quatro rotinas paralelas que geram leituras em intervalos distintos e realizam requisições `POST` para a API.
2. A **API REST** decodifica o JSON recebido, grava o registro no arquivo `iot.db` e disponibiliza os dados armazenados via `GET`.
3. O **Dashboard Web** é servido diretamente pela API na raiz (`/`) e realiza *polling* via `fetch` para atualizar a interface em tempo real.

## Preview

<div align="center">
  <img src="docs/dashboard.png" alt="dashboard iot em tempo real" width="850">
</div>

## Endpoints da API

| Método | Rota | Descrição |
| :--- | :--- | :--- |
| `POST` | `/api/sensor/data` | Recebe uma leitura de sensor em formato JSON e armazena no SQLite |
| `GET` | `/api/sensor/data` | Retorna as 100 leituras mais recentes armazenadas no banco em formato JSON |
| `GET` | `/` | Serve a interface web do Dashboard (`web/index.html`) |

### Exemplo de Payload (`POST /api/sensor/data`)

```json
{
  "sensorId": "T010",
  "type": "temperature",
  "value": 23.5,
  "timestamp": "2025-01-18T14:32:55Z"
}
```

## Como Executar

### Pré-requisitos

- [Go 1.27](https://go.dev) instalado (caso execute via código-fonte)

### 1. Executando via Código-Fonte

Abra **dois terminais** na pasta raiz do projeto:

**Terminal 1 — Iniciar a API e o Banco de Dados:**
```bash
go run cmd/api/main.go
```

**Terminal 2 — Iniciar o Simulador de Sensores:**
```bash
go run cmd/simulator/main.go
```
*(Pressione `Ctrl+C` no terminal do simulador para encerrar a geração de leituras de forma limpa).*

### 2. Gerando e Executando os Binários (Opcional)

Para compilar os executáveis na raiz do projeto:
```bash
go build -o api.exe cmd/api/main.go
go build -o simulator.exe cmd/simulator/main.go
```

### 3. Acessando o Dashboard

Com a API em execução, abra o navegador em:
```text
http://localhost:8080
```

---

<div align="center">
Desenvolvido por <a href="https://github.com/rafael-vincensi">rafael-vincensi</a> e Marcos Felipe Schmid
</div>
