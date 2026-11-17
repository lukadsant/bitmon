# Bitmon Protocol Specification (v1)

O **Bitmon Protocol** é uma especificação aberta para representação de criaturas virtuais autônomas e portáteis através de uma estrutura binária compacta de **64 bytes**.

Qualquer dispositivo, linguagem de programação (Go, C, C++, Python, Rust, JavaScript, etc.) ou meio de transporte físico (Tag RFID/NFC, Pendrive, Arquivo em Disco, RAM, QR Code ou Transmissão Sem Fio) capaz de armazenar ou transmitir 64 bytes pode gerar, ler e atualizar um Bitmon.

---

## 1. Disposição Binária da Memória (64 Bytes)

Todos os inteiros multibyte utilizam **Big-Endian (Network Byte Order)**.

| Offset (Hex) | Offset (Dec) | Tamanho | Tipo | Campo | Descrição |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `0x00..0x01` | 0..1 | 2 bytes | `char[2]` | **Magic Bytes** | Deve ser sempre `0x42, 0x4D` (ASCII `"BM"` para Bitmon). |
| `0x02` | 2 | 1 byte | `uint8` | **Protocol Version** | Versão do protocolo. Atualmente `0x01`. |
| `0x03` | 3 | 1 byte | `uint8` | **Species ID** | Identificador da espécie base (0 a 255). |
| `0x04..0x13` | 4..19 | 16 bytes | `char[16]` | **Name** | Nome do Bitmon em UTF-8/ASCII (preenchido com zeros à direita). |
| `0x14..0x17` | 20..23 | 4 bytes | `uint32` | **Experience (XP)** | Total de pontos de experiência acumulados. |
| `0x18` | 24 | 1 byte | `uint8` | **Level** | Nível atual do Bitmon (1 a 100). |
| `0x19` | 25 | 1 byte | `uint8` | **Hunger** | Nível de fome (0 = satisfeito, 100 = morrendo de fome). |
| `0x1A` | 26 | 1 byte | `uint8` | **Energy** | Nível de energia (0 = exausto, 100 = cheio de energia). |
| `0x1B` | 27 | 1 byte | `uint8` | **Happiness** | Nível de felicidade (0 = triste/deprimido, 100 = eufórico). |
| `0x1C` | 28 | 1 byte | `uint8` | **Health Status** | Estado vital: `0`=Normal, `1`=Dormindo, `2`=Doente, `3`=Em Viagem (Transit). |
| `0x1D` | 29 | 1 byte | `uint8` | **Branch ID** | Identificador de ramo genealógico / mitose (0=Tronco Alfa, 1..255=Ramos). |
| `0x1E..0x21` | 30..33 | 4 bytes | `uint32` | **Generation** | Contador monotônico de gerações / ações realizadas. |
| `0x22..0x29` | 34..41 | 8 bytes | `uint64` | **Birth Timestamp** | Unix Epoch (em segundos) do nascimento do Bitmon. |
| `0x2A..0x31` | 42..49 | 8 bytes | `uint64` | **Last Care Timestamp** | Unix Epoch (em segundos) da última vez que o Bitmon interagiu. |
| `0x32..0x3B` | 50..59 | 10 bytes | `bytes[10]` | **Genesis Hash (DNA)** | Hash de 10 bytes gerado no nascimento para unicidade universal. |
| `0x3C..0x3F` | 60..63 | 4 bytes | `uint32` | **CRC32 Checksum** | Checksum IEEE 802.3 calculado sobre os primeiros 60 bytes (`0x00..0x3B`). |

**Tamanho Total Exato:** **64 bytes (512 bits)**.

---

## 2. Validação e Integridade (CRC32)

1. Para verificar a integridade do pacote, calcula-se o **CRC32 (IEEE)** sobre os bytes do offset `0x00` até `0x3B` (60 bytes).
2. O valor resultante deve ser estritamente igual ao `uint32` armazenado nos bytes `0x3C..0x3F`.
3. Se o CRC32 for divergente, o arquivo ou a leitura da tag RFID deve ser rejeitada como corrompida.

---

## 3. Degradação Temporal (Tempo Real)

O Bitmon reage à passagem do tempo real:
$$\Delta t = \text{CurrentTimestamp} - \text{LastCareTimestamp}$$

- A cada **1 hora** de tempo decorrido no mundo real:
  - Fome aumenta em +5 (até o limite de 100).
  - Energia diminui em -3 (se acordado).
  - Se Fome for $> 80$ por mais de 12 horas, o status passa para `HealthStatus = 2` (Doente).

---

## 4. Filosofia de Mitose (Duplicação)

Se um sistema carregar dois Bitmons com o mesmo `Genesis Hash` e mesmo `Birth Timestamp`:
- Ambos descendem da mesma criatura.
- Caso ocorra divergência de histórico (ex: timestamps ou gerações diferentes), um dos nós deve assumir um novo `Branch ID` (ex: incrementando `Branch ID`), oficializando a **Mitose** e permitindo que ambas as linhagens continuem existindo sem corrupção.
