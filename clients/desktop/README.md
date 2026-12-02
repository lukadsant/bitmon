# Bitmon Desktop Shimeji, Farm Hub & Transport Carrier 🐲💻

Cliente nativo para Windows do ecossistema Bitmon, combinando a experiência de um **Desktop Shimeji** (mascote virtual flutuante e transparente que caminha sobre a barra de tarefas), um **System Tray Carrier** (ícone permanente na bandeja do sistema), um **Gerenciador de Pasto/Fazenda Nativo** e um **Centro de Transporte Completo** (QR Code na tela, varredura UDP na rede local e conexão com Cloud Relay com código de 6 dígitos sem depender de navegadores web).

Construído em **Rust** utilizando chamadas puras à API Win32 (`windows-sys`), alcançando uma pegada ultra-leve:
- **Tamanho do executável:** ~401 KB (monolítico, sem dependências externas ou runtimes pesados como Electron ou WebView).
- **Consumo de memória:** ~2.5 MB de RAM.
- **Uso de CPU:** 0.0% quando ocioso.
- **Foco não intrusivo:** Implementa `WM_MOUSEACTIVATE -> MA_NOACTIVATE`, garantindo que clicar ou arrastar o mascote **nunca roube o foco** do seu editor de código, terminal ou jogo.

---

## 🎮 Funcionalidades

### 1. Mascote Desktop (Shimeji)
- **Física de Gravidade e Barra de Tarefas:** O mascote caminha dinamicamente sobre a barra de tarefas do Windows (detectada via `SPI_GETWORKAREA`).
- **Arrastar e Soltar (Drag & Drop):** Clique com o botão esquerdo e arraste o Bitmon para qualquer ponto da tela; ao soltar, ele cairá com aceleração de gravidade até pousar novamente.
- **Carinho e Interação:** Um clique rápido aciona uma reação de felicidade com balão de coração (`❤️`) e ganho de status.
- **Balões de Fala e Expressões:** Exibe balões contextuais de fome (`🍖`), sono (`💤`), brincadeira (`⭐`) e carinho (`❤️`).
- **Inteligência Artificial Autônoma:** Alterna entre caminhar, olhar ao redor, descansar e dormir.

### 2. Bandeja do Sistema (System Tray)
- **Ícone Permanente:** Registrado via `Shell_NotifyIconW`.
- **Tooltip em Tempo Real:** Passe o mouse sobre o ícone para inspecionar nome, nível, porcentagem de saciedade e energia.
- **Clique com Botão Esquerdo no Tray:** Alterna entre ocultar o mascote na área de trabalho e trazê-lo de volta.
- **Duplo Clique no Tray:** Abre diretamente a Janela da Fazenda Nativa!
- **Notificações Toast/Balloon:** Dispara alertas quando o Bitmon estiver faminto (< 20% de saciedade).

### 3. Janela Nativa da Fazenda (Native Farm Hub)
Abre com um clique no menu ou duplo clique no Tray:
- **Pasto dos Bitmons (Grade 3x2):** Exibe até 6 criaturas encontradas na pasta local (`*.bitmon`), com slots vazios `[ + ]`.
- **Seleção de Mascote Ativo:** Clique em qualquer criatura do pasto e clique em `[ 👉 Definir como Mascote Ativo na Barra ]` para colocá-la para passear na tela.
- **Painel de Inspeção com Feedback Imediato:** Barras líquidas de Alimentado %, Energia %, Felicidade %, Nível, XP, Geração e DNA Hexadecimal. Ao cuidar, um banner visual confirma a ação imediatamente!
- **Ações de Cuidados Nativas:**
  - `[ 🍖 Alimentar ]`: Aumenta a saciedade, dá +5 de felicidade e +10 de XP.
  - `[ ⭐ Brincar ]`: Consome 10 de energia, dá +15 de felicidade e concede +25 de XP (com level-up automático).
  - `[ 🌙 Descansar ]`: Recupera energia para o máximo.
  - `[ 🧬 Mitose ]`: Clona a criatura selecionada gerando uma nova linhagem filha (`branch_id + 1`) que ocupa um slot livre do pasto!
- **Barra de Transporte, Rede & Compartilhamento:**
  - `[ 📁 Importar ]`: Seletor de arquivo nativo (`GetOpenFileNameW`) com validação de CRC32.
  - `[ 💾 Exportar ]`: Salva a criatura em qualquer pasta ou pendrive (`GetSaveFileNameW`).
  - `[ 📷 QR Code ]`: Exibe uma janela com o **QR Code nativo em alta resolução** gerado pelo próprio executável para você ler com a câmera do celular Android!
  - `[ 📡 Buscar Rede ]`: Dispara varredura UDP na rede local (Porta 9999 / Multicast `239.255.42.99`) descobrindo outros celulares e computadores com Bitmon ativos.
  - `[ ☁️ Enviar PIN ]`: Conecta via socket TCP ao Cloud Relay (porta 9999) e gera o código de 6 dígitos copiado automaticamente para a área de transferência.
  - `[ ☁️ Resgatar ]`: Lê o código de 6 dígitos copiado e faz o download direto da criatura para a fazenda.

### 4. Menu de Contexto (Botão Direito no Mascote ou no Tray)
- **Cabeçalho:** `🐲 [Nome] (Nv. [Level] | XP: [XP])`
- **Barras de Status:** `🥩 Alimentado: X% | ⚡ Energia: Y% | 💖 Felicidade: Z%`
- **🍖 Alimentar:** Alimenta a criatura.
- **⭐ Brincar:** Brinca e concede experiência (+XP).
- **🌙 Dormir / ☀️ Acordar:** Repõe energia.
- **🌾 Abrir Fazenda Nativa:** Abre a janela de gerenciamento e transporte.
- **🌐 Abrir Fazenda Web:** Opcional: abre o portal web local no navegador caso o servidor esteja rodando.
- **👁️ Ocultar / Mostrar Pet:** Mantém o mascote apenas no Tray sem poluir a tela.
- **❌ Sair:** Salva os dados no arquivo `.bitmon` e encerra o aplicativo.

---

## 📦 Protocolo Binário de 64 Bytes

O executável desktop lê e grava o arquivo de estado `.bitmon` nativo de 64 bytes com verificação de integridade CRC32 (IEEE 802.3):

```text
 0                   1                   2                   3
 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|   'B'   |   'M'   |  Versão (1)   |   SpeciesID   |   Nome ...    |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                           ... Nome (16 bytes)                 |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                              XP                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|     Level     |    Hunger     |    Energy     |   Happiness   |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|    Health     |   BranchID    |          Generation           |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                       Birth Timestamp                         |
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                     Last Care Timestamp                       |
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                     Genesis DNA (10 bytes)                    |
|                               +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                               |             CRC32             |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|            CRC32              |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

---

## 🚀 Como Executar

### Execução Direta no Windows
Basta dar dois cliques em `bitmon-desktop.exe` ou executá-lo pelo terminal:

```cmd
:: Executa com o monstro padrão (draco.bitmon)
bitmon-desktop.exe

:: Ou especifique o caminho de um arquivo .bitmon específico
bitmon-desktop.exe "C:\caminho\para\meu_monstro.bitmon"
```

### Compilação a partir do Código-Fonte

#### No Linux / WSL (Cross-compilation para Windows):
```bash
# 1. Instalar toolchain mingw
sudo apt-get install -y gcc-mingw-w64

# 2. Adicionar o target do Windows
rustup target add x86_64-pc-windows-gnu

# 3. Compilar em modo release
cd clients/desktop
cargo build --release --target x86_64-pc-windows-gnu

# O executável será gerado em target/x86_64-pc-windows-gnu/release/bitmon-desktop.exe
```

#### No Windows Nativo:
```cmd
cd clients/desktop
cargo build --release
```
