# 🐲 Bitmon Protocol (v1)

```
  ____  _ _                          
 | __ )(_) |_ _ __ ___   ___  _ __  
 |  _ \| | __| '_ ` _ \ / _ \| '_ \ 
 | |_) | | |_| | | | | | (_) | | | |
 |____/|_|\__|_| |_| |_|\___/|_| |_|
   -- Portable 64-byte Bit Creatures Protocol --
```

> *"Criaturas que são dados puros e podem viver em qualquer lugar."*

O **Bitmon Protocol** é uma especificação aberta para representação de criaturas virtuais autônomas, soberanas e portáteis através de uma estrutura binária ultra-compacta de **64 bytes (512 bits)**.

O Bitmon não depende de servidores centrais, internet ou bancos de dados proprietários. Ele foi projetado para habitar e transitar livremente entre qualquer substrato físico capaz de armazenar ou transmitir bytes: **Tags RFID/NFC, Pendrives, Cartões SD, Microcontroladores (ESP32/Arduino), Memória RAM, Arquivos de Disco, Ondas Sem Fio (Wi-Fi/Bluetooth) ou até Folhas de Papel impressas com QR Code**.

---

## 🧬 1. A Filosofia: Genótipo vs. Fenótipo

O coração do protocolo reside na separação estrita entre o dado e sua representação visual:

```
 [ ARQUIVO .bitmon (64 bytes de Dados Puros) ]  <--- GENÓTIPO (A Alma)
                      │
                      ▼
            ┌──────────────────┐
            │     TRADUTOR     │  <--- INTERPRETADOR / VIEW LAYER
            └─────────┬────────┘
                      │
     ┌────────────────┼─────────────────┬──────────────────┐
     ▼                ▼                 ▼                  ▼
 [Terminal Retrô] [Telinha OLED]   [Língua Humana / Lore] [Prompt de IA / 3D]
 Pixel Art 16x16  SSD1306 128x64   "Uma serpente..."      "High detail anime..."
```

### O Bitmon é como um "Arquivo MIDI" Biológico
Um arquivo MIDI de música não guarda sons gravados; ele guarda apenas instruções numéricas puras (*"toque a nota Dó no tempo X"*). O teclado onde ele toca decide se vai soar como um sintetizador retrô 8-bit ou como uma orquestra sinfônica.
Com o Bitmon é idêntico: **os 64 bytes guardam o DNA e o estado da criatura**. O dispositivo onde ele é aberto tem total liberdade para traduzi-lo em pixel art retrô, um modelo 3D moderno ou uma narrativa literária!

### A Regra da Mitose (Abraçando a Natureza dos Bits)
Em vez de implementar sistemas burocráticos de DRM e antipirataria que tentam impedir a cópia natural de arquivos:
- Se um jogador copiar o arquivo `.bitmon` para outra máquina, o protocolo reconhece a duplicação como uma **Mitose Biológica**.
- Uma nova ramificação genealógica nasce (`BranchID`), permitindo que as duas criaturas evoluam de formas diferentes e se reencontrem no futuro como irmãos de mesma linhagem ancestral!

### A Pokébola Digital (Transporte Atômico)
Ao transferir o Bitmon oficialmente para uma mídia física externa (como um pendrive ou tag RFID), o jogo coloca a cópia local no estado **`EM VIAGEM 🚀`**, garantindo a imersão de que o companheiro viajou fisicamente no seu chaveiro.

### 🧭 O Paradoxo do Navio de Teseu: Qual Bitmon é o Verdadeiro?
O clássico paradoxo filosófico questiona se um navio que teve todas as suas tábuas substituídas ao longo do tempo ainda é o mesmo navio. No Bitmon, quase todos os bytes mudam com o tempo: ele ganha XP, sobe de nível, adoece, cura e acumula milhares de gerações de cuidado. E caso o arquivo seja duplicado, uma cópia pode virar um guerreiro de fogo enquanto a outra vira um mago de gelo. **Qual deles é o verdadeiro?**

A resposta do Protocolo Bitmon é: **Ambos são o verdadeiro.**
- **A Matéria é Efêmera:** Quase todas as células do corpo humano são substituídas a cada 7 anos; não temos quase nenhum átomo de quando éramos crianças. O que nos define não é a matéria de carbono ou silício, mas a **continuidade da memória, da história e do DNA**.
- **A Ilusão da Cópia:** No universo da informação pura, copiar não degrada a verdade. Se o Bitmon habita uma tag RFID, o emulador de Game Boy ou uma folha de papel, todos são a criatura real habitando suportes físicos distintos.
- **Irmãos de Linhagem:** Ao passar por uma mitose, os monstros tornam-se como gêmeos univitelinos: partilham o mesmo DNA primordial (`GenesisDNA`), mas conquistam o direito sagrado de escrever seus próprios destinos.

> *"O corpo pode ser de plástico, silício, onda de rádio ou papel. A verdadeira existência é a jornada da informação que se recusa a ser esquecida."*

---

## 💾 2. Especificação Binária dos 64 Bytes (Wire Format)

Todos os inteiros multibyte utilizam **Big-Endian (Network Byte Order)**.

| Offset | Tamanho | Tipo | Campo | Descrição |
| :--- | :--- | :--- | :--- | :--- |
| `0x00..0x01` | 2 bytes | `char[2]` | **Magic Bytes** | Deve ser sempre `0x42, 0x4D` (`"BM"`). |
| `0x02` | 1 byte | `uint8` | **Version** | Versão do protocolo (atualmente `0x01`). |
| `0x03` | 1 byte | `uint8` | **Species ID** | Identificador de espécie (0 a 255). |
| `0x04..0x13` | 16 bytes | `char[16]` | **Name** | Nome da criatura em UTF-8 (padded com zeros). |
| `0x14..0x17` | 4 bytes | `uint32` | **Experience (XP)** | Total de pontos de experiência. |
| `0x18` | 1 byte | `uint8` | **Level** | Nível atual do Bitmon (1 a 100). |
| `0x19` | 1 byte | `uint8` | **Hunger** | Nível de fome (0 = satisfeito, 100 = faminto). |
| `0x1A` | 1 byte | `uint8` | **Energy** | Nível de energia (0 = exausto, 100 = cheio de energia). |
| `0x1B` | 1 byte | `uint8` | **Happiness** | Nível de felicidade (0 = triste, 100 = eufórico). |
| `0x1C` | 1 byte | `uint8` | **Health Status** | `0`=Normal, `1`=Dormindo, `2`=Doente, `3`=Em Viagem. |
| `0x1D` | 1 byte | `uint8` | **Branch ID** | Identificador do ramo genealógico / mitose. |
| `0x1E..0x21` | 4 bytes | `uint32` | **Generation** | Contador de ações e transferências. |
| `0x22..0x29` | 8 bytes | `uint64` | **Birth Timestamp** | Unix Epoch (segundos) de nascimento. |
| `0x2A..0x31` | 8 bytes | `uint64` | **Last Care** | Unix Epoch (segundos) da última interação. |
| `0x32..0x3B` | 10 bytes | `bytes[10]` | **Genesis DNA** | 80 bits de entropia criptográfica imutável. |
| `0x3C..0x3F` | 4 bytes | `uint32` | **CRC32 Checksum** | Checksum IEEE 802.3 sobre os primeiros 60 bytes. |

**Tamanho Total Exato:** **64 bytes (512 bits)**.

---

## 🦴 3. A Taxonomia dos 14 Formatos Corporais (Shapes)

Inspirado na classificação anatômica oficial de Pokémon (Bulbapedia), o protocolo organiza as espécies em **14 arquétipos corporais**, cada um com regras rígidas de compatibilidade de membros e física de locomoção:

1. **Apenas Cabeça** (Flutuante com *Bobbing* vertical $\pm 1$ pixel — ex: *Gastly / Koffing*)
2. **Cabeça e Pernas** (Passos bípedes curtos — ex: *Oddish / Torchic*)
3. **Aquático com Barbatanas** (Ondulação fluida de nadadeiras — ex: *Magikarp / Goldeen*)
4. **Insetoide** (Segmentado com múltiplas patas — ex: *Caterpie / Spinarak*)
5. **Quadrúpede Clássico** (Apoio estável no solo em 4 patas — ex: *Bulbasaur / Eevee*)
6. **Múltiplos Pares de Asas** (Batimento acelerado de asas — ex: *Butterfree / Scyther*)
7. **Múltiplos Corpos / Enxame** (Sincronia de múltiplos núcleos — ex: *Dugtrio / Magneton*)
8. **Tentáculos / Polimórfico** (Ondulação de tentáculos — ex: *Tentacool / Octillery*)
9. **Cabeça e Base Terrestre** (Fixo no solo — ex: *Diglett / Weepinbell*)
10. **Bípede com Cauda** (Postura ereta com cauda de equilíbrio — ex: *Charmander / Lucario*)
11. **Bípede sem Cauda** (Silhueta humanoide compacta — ex: *Machop / Gardevoir*)
12. **Alado / Par de Asas** (Voo por asas amplas — ex: *Pidgey / Zubat*)
13. **Serpentino Sinuoso** (Rastejo lateral em curva senoidal — ex: *Ekans / Dratini*)
14. **Cabeça e Braços Flutuante** (Braços laterais proeminentes — ex: *Geodude / Duskull*)

---

## 🐣 4. O Ciclo de Vida (Padrões de Pixel Art Digimon V-Pet)

Inspirado nos clássicos **Digimon Virtual Pets da Bandai (1997)**, as criaturas crescem através de estágios de vida determinados pelo nível (`Level`):

- **Bebê I / Fresh (Nível 1..5):** Esfera primordial compacta de $8\times 8$ a $10\times 10$ pixels no centro da tela. Olhos gigantes expressivos ($2\times 2$ e $3\times 3$) com **highlight branco de reflexo**.
- **Bebê II / In-Training (Nível 6..14):** Esfera de $12\times 12$ pixels com orelhas/chifre, pezinhos e boquinha dentada afiada.
- **Criança / Rookie (Nível 15..29):** Proporção *Chibi* $1:1$ com o **Shape anatômico desabrochado**.
- **Campeão / Adulto (Nível 30..50):** Ocupa o grid de $16\times 16$ pixels até as bordas com garras e postura predatória plena.
- **Mega / Cibernético (Nível 51..100):** Máxima complexidade, couraças metálicas e asas hiper-evoluídas.

---

## 🚀 5. Implementação de Referência (CLI em Go)

Este repositório contém a **Implementação de Referência oficial em Go**, com terminal TrueColor 24-bit de alta definição (usando caracteres de meio-bloco Unicode `▀`) e exportador de imagens PNG sem dependências externas.

### Compilação
```bash
go build -o bitmon cmd/bitmon/main.go
```

### Comandos Disponíveis

#### 🏡 Rancho Virtual (Digi-Farm)
Varre todos os arquivos `.bitmon` do diretório e exibe o rancho interativo lado a lado:
```bash
./bitmon farm
# Pressione [A] para alimentar todos os residentes de uma vez!
```

#### 🌿 Povoar a Fazenda com os 14 Shapes
Gera automaticamente 14 Bitmons autênticos cobrindo toda a taxonomia anatômica e diferentes estágios de vida:
```bash
./bitmon seed-farm .
```

#### 🎮 Modo Virtual Pet Animado (Ao Vivo)
Inicia o simulador em tempo real com animação de respiração, sono e controles pelo teclado:
```bash
./bitmon live draco.bitmon
# [A]limentar  |  [B]rincar (+XP)  |  [S]oneca  |  [Q]sair
```

#### 📖 Tradutor Semântico (Lore e Prompts de IA)
Traduz os 64 bytes para biologia descritiva em português e prompt pronto para IAs gerarem arte em 4K ou modelos 3D:
```bash
./bitmon describe examples/samples/naja.bitmon
```

#### 🔍 Inspecionar Criatura
Desenha o sprite TrueColor do Bitmon ao lado da ficha com barras de Fome, Energia e Felicidade:
```bash
./bitmon inspect draco.bitmon
```

#### 📱 Portal Celular ↔ PC (Web App PWA & QR Code)
Inicia um portal web local e desenha um QR Code direto no terminal para pareamento com smartphone:
```bash
./bitmon portal draco.bitmon
```
- **Porta Adaptativa Inteligente:** Se a porta padrão (8080) já estiver ocupada por Docker, Apache ou outro serviço, o Bitmon testa e adapta automaticamente para a próxima porta livre (8081, 8082...), atualizando o QR Code na hora sem travar o sistema.
- **Zero instalação no celular:** Abra no Safari ou Chrome do celular escaneando o QR Code da tela do seu computador.
- **Embarque Atômico:** Toque em `🚀 Embarcar no Celular`. O Bitmon entra em viagem no PC (bloqueado contra cópias fantasmas) e passa a residir no armazenamento local do celular (`localStorage`).
- **Interação 100% Offline na Rua:** Saia de casa sem internet! O sprite do monstro continua visível e respirando (graças ao cache em Data URI), e ações como Alimentar, Brincar e Soneca geram XP, aumentam níveis e atualizam a estrutura binária com CRC32 autônomo no navegador do celular.
- **Retorno via Wi-Fi:** Ao voltar para a mesma rede do PC, toque em `🏠 Devolver ao PC`. Todo o XP e nível conquistados no celular são sincronizados de volta para o arquivo `.bitmon` do computador!

#### 📡 Transferência 100% Offline (Sem Roteador nem Wi-Fi)
Se você estiver na rua, em uma rede corporativa com isolamento de clientes ou no meio de uma floresta sem sinal:
1. **Enviar do PC para o celular:**
   ```bash
   ./bitmon beam draco.bitmon
   ```
   Exibe o QR Code e string Base64 no terminal. No Web App do celular, toque em `📷 Importar` e cole ou escaneie o código.
2. **Devolver do celular para o PC:**
   No Web App do celular, toque em `📡 Código Offline` e copie o código. No terminal do PC, execute:
   ```bash
   ./bitmon receive draco.bitmon <código>
   # Ou apenas ./bitmon receive draco.bitmon e cole quando solicitado
   ```
   O PC valida o CRC32, restaura o status para normal e grava o arquivo com todo o progresso!

#### 📡 Varredura de Rede Local (P2P LAN Discovery via UDP 9999)
Em vez de digitar IPs manualmente, os dispositivos na mesma rede (Ethernet $\leftrightarrow$ Wi-Fi) descobrem uns aos outros e localizam criaturas automaticamente:
```bash
# Varre a rede e lista todos os computadores rodando o portal e seus monstros
./bitmon scan-lan

# Pergunta para todas as máquinas da rede: "Onde está o Bitmon Draco?"
./bitmon locate Draco
```

#### ☁️ Bitmon Cloud Relay: Trocas P2P entre Redes Diferentes e 4G/5G
Quando dois jogadores **não estão na mesma rede local** (ex: PC no cabo de casa e Celular nos dados móveis 4G/5G, ou amigos em cidades diferentes), o Bitmon utiliza um **Servidor de Rendezvous / Relay** ultraleve. O remetente deposita o pet e gera um código amigável de 6 dígitos; o destinatário resgata pelo código com remoção atômica instantânea (sem chance de clonagem):

```bash
# 1. Iniciar o servidor de relay (na nuvem ou localmente para testes na porta 8082):
./bitmon relay 8082
# Ou via microserviço dedicado:
go run ./cmd/relay 8082

# 2. Jogador 1 (PC): Deposita o Bitmon na nuvem e recebe o código de resgate
./bitmon cloud-drop draco.bitmon
# Saída:
# 🚀 Bitmon Depositado na Nuvem com Sucesso!
#   🔑 CÓDIGO:   834-291
#   🛡️ CancelKey: a9f8e2... (para resgatar de volta se desistir)
#   ⏳ Validade:  10 minutos

# 3. Jogador 2 (Celular no 4G ou outro PC): Resgata o Bitmon pelo código
./bitmon cloud-claim 834-291 draco.bitmon

# (Opcional) Cancelar depósito e recuperar o monstrinho antes do resgate:
./bitmon cloud-cancel 834-291 a9f8e2... draco.bitmon
```

#### 📱 Cliente Nativo Android (Zero Sandbox de Navegador)
Disponível em [`clients/android/`](clients/android/):
- **UDP Broadcast & Multicast:** Utiliza `DatagramSocket` e `WifiManager.MulticastLock` na porta `9999` para descobrir PCs e dispositivos na rede local mesmo quando navegadores móveis bloqueiam sockets de rede.
- **Leitor Binário Nativo:** Decodifica e codifica os 64 bytes com CRC32 IEEE 802.3 em Kotlin puro.
- **Acampamento, Coleção e Cuidados Offline:** Interface com acampamento interativo, grid de coleção, tela de cuidados com decaimento em tempo real, notificações e widget nativo.
- **Pacotes Visuais Ativáveis:** Alterne instantaneamente entre **Moderno HD (Colorido)**, **Retrô Pixel Art (P&B / estilo Game Boy)** ou **Emoji Clássico**.

#### 💻 Cliente Nativo Desktop Windows (Shimeji & Farm Hub em Rust)
Disponível em [`clients/desktop/`](clients/desktop/):
- **Mascote na Área de Trabalho (Shimeji):** Compilado em Rust puro via Win32 API (~450 KB, sem Electron), caminha sobre a barra de tarefas sem roubar foco das suas janelas.
- **System Tray + Fazenda Nativa:** Gerencie até 6 Bitmons locais, faça mitose, gere QR Codes nativos, descubra nós na LAN via UDP ou transfira pelo Cloud Relay.

#### 🖼️ Exportador de Imagem PNG em Alta Resolução
Gera uma imagem `.png` em pixel art nítida (ex: 256x256 pixels com escala 16x):
```bash
./bitmon render-png draco.bitmon draco.png 16
```

#### 🚀 Viagem e Retorno (Transporte Físico)
Exporta o monstro para um pendrive ou tag RFID, travando o arquivo local em modo de viagem:
```bash
./bitmon travel draco.bitmon /media/usb/draco.bitmon   # Bloqueia local, ativa no pendrive
./bitmon return draco.bitmon /media/usb/draco.bitmon   # Restaura local com o XP ganho fora
```

#### 🏛️ Galeria de Formatos & Demonstração Evolutiva
```bash
./bitmon gallery          # Desfile visual dos 14 formatos corporais
./bitmon evo-demo 10      # Demonstração evolutiva de 4 estágios da espécie 10
```

#### 🔬 Hex Dump dos 64 Bytes
Inspeciona os bytes brutos ou converte para JSON:
```bash
./bitmon dump draco.bitmon          # Hex dump com offsets
./bitmon dump draco.bitmon --json   # Representação JSON para depuração
```

---

## 🐍 6. Interoperabilidade: Crie o seu Próprio Gerador!

Como o Bitmon é um protocolo aberto, qualquer pessoa pode criar geradores ou leitores em qualquer linguagem.

Veja como é simples gerar um Bitmon válido de 64 bytes em **Python puro** com apenas 30 linhas ([examples/python/generator.py](examples/python/generator.py)):

```python
import struct, time, os, zlib

def create_bitmon(name: str, species_id: int = 5) -> bytes:
    name_bytes = name.encode('utf-8')[:16].ljust(16, b'\x00')
    birth_time = int(time.time())
    
    # 60 bytes de payload em Big-Endian ('>')
    payload = struct.pack(
        ">2sBB16sIBBBBBBIQQ10s",
        b"BM", 1, species_id, name_bytes,
        150, 2, 10, 95, 90, 0, 0, 1,
        birth_time, birth_time, os.urandom(10)
    )
    # Checksum CRC32 sobre os 60 bytes
    crc = zlib.crc32(payload) & 0xffffffff
    return payload + struct.pack(">I", crc)

with open("meu_monstro.bitmon", "wb") as f:
    f.write(create_bitmon("Solaris", 5))
```

Ao executar o script acima, o nosso aplicativo em Go abrirá o seu monstro gerado em Python com **100% de compatibilidade**!

### 🌉 Conversores de Outros Jogos (Pokémon, Digimon, Chao Garden, MMOs)
Quer entender como importar criaturas de outros jogos para o Bitmon e devolvê-las sem perda de dados (*Lossless Roundtrip*), ou como o protocolo lida com pets de MMOs?
Consulte o guia completo:
👉 **[Guia de Conversores Bidirecionais & Interoperabilidade](docs/CONVERTERS.md)**

### 🌐 Redes, Modelo OSI e Pilares de Protocolos na Prática
O Bitmon foi projetado como um estudo aprofundado de redes de computadores, implementando desde pacotes binários brutos até descoberta P2P via UDP e sessões atômicas.
Consulte os guias técnicos de revisão:
- 👉 **[Módulos 1 a 16: Fundamentos de Redes no Bitmon](docs/fundamentosredes.md)**
- 👉 **[Módulos 17 a 20: Troubleshooting, Nuvem e Sistemas Numéricos](docs/MODULOS_17_A_20.md)**
- 👉 **[Módulo 5A: Guia Completo do Modelo OSI no Bitmon Protocol](docs/NETWORKING_OSI.md)**
- 👉 **[Módulo 5B: Os 6 Pilares dos Protocolos de Comunicação](docs/NETWORK_PROTOCOL_PILLARS.md)**
- 👉 **[Módulo 5C: Comparativo Modelo TCP/IP vs. Modelo OSI](docs/TCPIP_VS_OSI_MODELS.md)**

### 🧠 Pesquisa & Arquitetura Futura
- 👉 **[Arquitetura de IA Biológica (FlyWire) & Protocolo Modular TLV](docs/FLYMON_ARCHITECTURE.md)**

---

## 📁 Estrutura do Repositório

```text
bitmon/
├── SPEC.md                 # Especificação técnica do formato binário de 64 bytes
├── cmd/                    # Executáveis CLI (bitmon e servidor cloud relay)
├── pkg/                    # Pacotes Go (codec binário, farm, portal web, LAN UDP, relay, render)
├── clients/
│   ├── android/            # Cliente nativo Android (Kotlin + Gradle)
│   └── desktop/            # Cliente nativo Windows Shimeji & Farm Hub (Rust Win32)
├── docs/                   # Guias de redes, conversores e arquitetura futura
├── examples/
│   ├── python/             # Gerador interoperável de 64 bytes em Python
│   └── samples/            # Arquivos .bitmon e sprites PNG de exemplo
└── draco.bitmon            # Criatura de exemplo pronta para testes rápidos
```

---

## 📄 Licença & Créditos

Protocolo e código abertos sob a licença [MIT](LICENSE). Qualquer desenvolvedor, maker ou artista é livre para implementar o protocolo Bitmon em qualquer hardware, software ou jogo.

Avisos e atribuições de recursos de terceiros podem ser consultados em [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
