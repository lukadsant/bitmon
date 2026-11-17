# 🌉 Guia de Interoperabilidade e Conversores Bidirecionais

O **Protocolo Bitmon** foi desenhado para atuar como o **"Esperanto das Criaturas Digitais"** — um formato aberto e universal capaz de intermediar a passagem de monstros entre diferentes motores de jogos, consoles e mídias físicas.

Este documento detalha como desenvolvedores podem construir **Conversores (Bridges)** entre o ecossistema Bitmon e outros jogos (Pokémon, Digimon, Tamagotchi, Chao Garden, etc.), preservando os dados originais sem perdas (*Lossless Roundtrip*), além de explicar as diferenças fundamentais entre jogos locais e MMOs com servidores centrais.

---

## 1. O Desafio da Conversão de Mão Dupla (Roundtrip)

Um arquivo `.bitmon` possui exatamente **64 bytes**, contendo o núcleo biológico e de status da criatura.

No entanto, jogos complexos armazenam atributos muito específicos que não fazem parte do padrão universal:
- **Pokémon (Gen 3 .pk3):** 100 bytes (4 golpes específicos, Pokébola de captura, Trainer ID, Secret ID, Ribbons de concurso).
- **Digimon World (PS1):** Valores de disciplina, cansaço acumulado, número de erros de cuidados.
- **Sonic Adventure (Chao .vms):** Gráficos de transformação para Hero/Dark Chao.

Se você simplesmente convertesse esses 100~200 bytes para 64 bytes e descartasse o resto, o retorno ao jogo original seria imperfeito (*lossy*). 

Para resolver isso de forma elegante, o Protocolo Bitmon define **duas estratégias de preservação de dados**:

---

## 2. As Duas Estratégias de Preservação Sem Perdas

```mermaid
flowchart TD
    subgraph JogoOrigem["Jogo de Origem (Ex: Pokémon FireRed .sav)"]
        SaveOriginal["Dados Nativos Completos (100 bytes)<br/>Golpes, ID do Treinador, Pokébola, Ribbons"]
    end

    subgraph Bridge["Conversor Bidirecional"]
        Extractor["Extrator / Injetor"]
    end

    subgraph MidiaFisica["Mídia Física (Tag RFID / Pendrive)"]
        Bloco0["Bloco 0 (Bytes 0..63):<br/>Bitmon Core Universal (64 bytes)"]
        Bloco1["Bloco 1 (Bytes 64..200):<br/>Payload Nativo Preservado"]
    end

    SaveOriginal -->|"1. Exporta para Tag"| Extractor
    Extractor --> Bloco0 & Bloco1
    
    Bloco0 -->|"2. Viaja no mundo real, treina, ganha XP"| Bloco0
    
    Bloco0 & Bloco1 -->|"3. Importa de volta"| Extractor
    Extractor -->|"Aplica novo Nível/XP mantendo golpes originais"| SaveOriginal
```

### Estratégia 1: Payload Estendido na Tag RFID (100% Offline e Físico)
A maioria das tags RFID/NFC comerciais (como a **NTAG215** ou **Mifare Classic 1K**) possui entre **504 e 1024 bytes** de memória regravável:
- **Bloco 0 (Bytes 0 a 63):** O **Bitmon Core oficial de 64 bytes**. Qualquer dispositivo compatível (terminal, chaveiro com ESP32, leitor de mesa) lê esses 64 bytes para você alimentar, brincar e lutar com seu monstro na rua.
- **Bloco 1 (Bytes 64 em diante):** A **"Bagagem Nativa" do jogo de origem** (os 100 bytes intocados do Pokémon ou do Tamagotchi).

**Como funciona a mágica da volta:**
1. O monstro viaja na tag RFID e ganha XP (vai do Nível 40 para o Nível 45).
2. Ao aproximar a tag de volta do PC com o emulador:
   - O conversor lê a Bagagem Nativa do Bloco 1.
   - Lê o novo Nível e XP conquistados no Bloco 0.
   - Atualiza o nível no save original e o reinsere no jogo **mantendo intactos 100% dos seus golpes, ID e dados específicos**!

---

### Estratégia 2: O Cofre Dimensional por Hash (Vault Pattern)
Se a mídia física for restrita (ex: uma tag RFID menor de apenas 64 bytes ou um cartão de papel com QR Code):
1. No momento da exportação, o conversor armazena o save nativo em um diretório local:
   `vault/<GenesisDNA>.pk3`
2. O `GenesisDNA` de 10 bytes do Bitmon funciona como a **chave criptográfica do cofre**.
3. O monstrinho viaja pelo mundo apenas com seus 64 bytes leves de Bitmon.
4. Ao retornar ao computador de origem, o conversor busca o arquivo original pela chave do DNA, funde a experiência acumulada e devolve a criatura ao save nativo.

---

## 3. O Cenário de MMOs e Jogos com Servidor Central

Uma dúvida recorrente e crucial de arquitetura é:
> *"Se o meu pet vive em um MMO (World of Warcraft, Final Fantasy XIV, PokeMMO, Tibia), eu posso movê-lo para um Bitmon e devolvê-lo depois?"*

### A Realidade dos Servidores Fechados
- **Em Jogos Offline / Locais (GBA, PS1, Emuladores, V-Pets):** O jogador é o **proprietário soberano do save** (`.sav`). Ele tem permissão de leitura e escrita direta no arquivo. Logo, o ato de "Mover" (recortar de um lugar e colar em outro) é totalmente possível.
- **Em MMOs com Servidor Central:** Os dados do monstro residem no **banco de dados da empresa** na nuvem (Blizzard, Square Enix, etc.). O jogador não possui permissão de escrita direta no banco de dados do servidor para "apagar" o pet de lá.

### O que acontece no caso de um MMO?
A menos que os desenvolvedores do MMO implementem uma API oficial de transferência em custódia (*Escrow / Lock API*), **o ato não é uma movimentação atômica, mas sim uma CLONAGEM / PROJEÇÃO HOLOGRÁFICA (Digital Twin):**

1. **Leitura do Snapshot:** O conversor lê os atributos do seu pet no MMO (via API de inspeção, leitor de logs ou addon do jogo) e gera a certidão de nascimento do Bitmon de 64 bytes com os mesmos stats e nome.
2. **Vida Paralela (Mitose):**
   - O pet original **continua existindo no servidor do MMO**.
   - O Bitmon passa a ser o seu **avatar físico do mundo real** que viaja com você no chaveiro RFID ou vive na sua fazenda local (`bitmon farm`).
3. **Se o MMO permitir no futuro (Servidores Comunitários ou APIs Oficiais):**
   - Um servidor de MMO com mod pode implementar a regra de custódia: ao exportar para Bitmon, o pet entra em estado de *"Dormindo no Estábulo (Bloqueado)"* no jogo online até que a tag RFID volte com a assinatura atualizada!

---

## 4. Tabela de Mapeamento de Atributos (Bitmon $\leftrightarrow$ Outros Jogos)

| Atributo no Bitmon | Mapeamento em Pokémon (Gen 3) | Mapeamento em Digimon World |
| :--- | :--- | :--- |
| **`Name`** (16 bytes) | Nickname do Pokémon (codificado em tabela GBA) | Nome do parceiro Digimon |
| **`Level`** (1 a 100) | Nível exato da criatura | Nível de maturidade / Estágio |
| **`XP`** (uint32) | Pontos de experiência na curva da espécie | Experiência de batalha |
| **`Happiness`** (0 a 100) | Felicidade do monstro (0 a 255) | Felicidade / Felicidade do parceiro |
| **`Hunger`** (0 a 100) | N/A (em Pokémon) | Nível de fome e peso em gramas |
| **`GenesisDNA[0]`** | **PID & Flag de SHINY (Brilhante)** | Paleta de cor e mutação |
| **`GenesisDNA[2..7]`** | **IVs (0 a 31)** em HP, Atk, Def, Spe, SpA, SpD | Bônus genéticos de atributos |

---

## 5. Conclusão

O Bitmon não tenta competir com os formatos nativos dos jogos — ele atua como o **elo físico e universal de transporte**. 

Criar um conversor para o seu jogo favorito consiste em apenas implementar duas funções:
1. `ExportToBitmon(nativeSave) -> (*Bitmon, nativePayload)`
2. `ImportFromBitmon(*Bitmon, nativePayload) -> updatedNativeSave`

Qualquer desenvolvedor é livre para criar bridges entre o Bitmon e qualquer universo de jogos!
