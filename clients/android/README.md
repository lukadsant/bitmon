# Bitmon Android Client & LAN P2P Carrier

Cliente nativo Android para o **Bitmon Protocol** (especificação binária aberta de 64 bytes).

Diferente de navegadores web móveis (Safari, Chrome) onde sandboxes de segurança da W3C impedem a abertura de sockets UDP crus e transmissões broadcast, este cliente nativo tem acesso direto a sockets `DatagramSocket` e `WifiManager.MulticastLock`, permitindo comunicação ponto a ponto (P2P) descentralizada em rede local sem depender de internet externa ou servidores centrais na nuvem.

---

## 📡 Como Funciona o P2P LAN Discovery

```mermaid
sequenceDiagram
    autonumber
    participant App as 📱 Android Client (Wi-Fi)
    participant LAN as 🌐 Rede Local (UDP 9999)
    participant PC as 💻 PC / WSL2 (Ethernet)

    Note over PC: bitmon portal draco.bitmon
    App->>LAN: Broadcast UDP: {"type":"DISCOVER"}
    LAN->>PC: Entrega datagrama
    PC-->>App: Resposta UDP: {"type":"ANNOUNCE","node_id":"PC-Gaming","http_port":8081,"bitmons":["Draco"]}
    Note over App: Exibe PC e Draco no Radar
    App->>PC: GET http://192.168.1.3:8081/api/raw
    PC-->>App: 64 bytes binários puros
    Note over App: Valida CRC32 e carrega Draco offline
    Note over App: Usuário alimenta e brinca offline (+XP)
    App->>PC: POST http://192.168.1.3:8081/api/raw (64 bytes atualizados)
    PC-->>App: 200 OK (Criatura sincronizada no PC)
```

1. **Broadcast Discovery (UDP 9999):** O app envia um datagrama JSON `{"type":"DISCOVER"}` para `255.255.255.255:9999`.
2. **Auto-Announcement:** Qualquer computador na rede rodando `./bitmon portal <arquivo>` responde imediatamente com seu nome, porta HTTP e monstros residentes.
3. **Pergunta Direta ("Onde está meu Bitmon?"):** O app envia `{"type":"WHO_HAS","target":"Draco"}`. O nó que detém o monstro responde com `{"type":"FOUND", ...}`.
4. **Transferência P2P sem perdas:** O app baixa os 64 bytes exatos via `/api/raw`, verifica o checksum IEEE 802.3 CRC32, e permite cuidar do pet offline.
5. **Sincronização de volta para o PC:** Com 1 toque, o app devolve os 64 bytes atualizados para o arquivo do PC.

---

## 📁 Estrutura do Projeto

```
clients/android/
  ├── build.gradle.kts          # Configuração Gradle raiz
  ├── settings.gradle.kts       # Módulos :core e :app
  ├── gradle.properties
  ├── core/                     # Módulo Kotlin puro (Codec 64 bytes e Parser UDP)
  │   ├── src/main/kotlin/org/bitmon/core/
  │   │   ├── BitmonModel.kt     # Modelo de dados Bitmon
  │   │   ├── BitmonBinary.kt    # Pack / Unpack de 64 bytes com CRC32 IEEE 802.3
  │   │   └── DiscoveryParser.kt # Parser de mensagens UDP LAN
  │   └── src/test/kotlin/       # Testes unitários JUnit 5 automatizados
  └── app/                      # Módulo da Aplicação Android
      ├── src/main/AndroidManifest.xml
      ├── src/main/java/org/bitmon/
      │   ├── MainActivity.kt    # Interface Retrô, radar LAN e ações do pet
      │   └── network/
      │       ├── LanDiscoveryManager.kt # UDP DatagramSocket + MulticastLock
      │       └── BitmonClient.kt        # Cliente HTTP REST para sincronização P2P
      └── src/main/res/          # Layouts e temas visuais retrô
```

---

## 🚀 Como Compilar e Obter o APK

### 1. Compilar o APK via Linha de Comando (Sem Android Studio) ⚡
Se você tem as ferramentas de linha de comando configuradas:
```bash
./gradlew assembleDebug
```
O APK é gerado em:
`app/build/outputs/apk/debug/app-debug.apk`

### 2. Como Instalar no Celular:
- **Direto via USB (`adb`) ou Transferência Local:** Instale o arquivo gerado em `clients/android/app/build/outputs/apk/debug/app-debug.apk`.
- **Pelo Navegador do Celular:** Abra o `./bitmon portal <arquivo>`, escaneie o QR Code com a câmera do celular e toque no botão **"📱 Baixar App Nativo Android (.apk)"** (você também pode definir a variável `BITMON_APK_PATH` para apontar para o APK).

### 3. Abrir no Android Studio (Opcional - Para editar layouts visuais)
1. Abra o **Android Studio**.
2. Selecione **Open** e aponte para a pasta `clients/android/` dentro do repositório clonado.
3. Conecte seu smartphone via USB com Depuração USB ativa ou inicie um emulador.
4. Clique em **Run 'app'** (`Shift + F10`).
