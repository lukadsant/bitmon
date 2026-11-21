package main

import (
	"bufio"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/discovery"
	"bitmon/pkg/farm"
	"bitmon/pkg/portal"
	"bitmon/pkg/render"
	"bitmon/pkg/render/digimon"
	"bitmon/pkg/render/shapes"
	"bitmon/pkg/relay"
	"bitmon/pkg/translator"
	"bitmon/pkg/transport"
	"net/http"
)

func printBanner() {
	fmt.Println(`
  ____  _ _                          
 | __ )(_) |_ _ __ ___   ___  _ __  
 |  _ \| | __| '_ ` + "`" + ` _ \ / _ \| '_ \ 
 | |_) | | |_| | | | | | (_) | | | |
 |____/|_|\__|_| |_| |_|\___/|_| |_|
   -- Portable 64-byte Bit Creatures --`)
}

func progressBar(val uint8, max uint8, fillChar, emptyChar string) string {
	totalBlocks := 15
	filled := int((float64(val) / float64(max)) * float64(totalBlocks))
	if filled > totalBlocks {
		filled = totalBlocks
	}
	return strings.Repeat(fillChar, filled) + strings.Repeat(emptyChar, totalBlocks-filled)
}

func cmdCreate(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon create <nome> [especie_id (1..14)] [arquivo_destino]")
		fmt.Println("Formatos Anatômicos (14 Shapes):")
		for s := 1; s <= 14; s++ {
			shape := shapes.BodyShape(s)
			name, loco := shape.Info()
			fmt.Printf("  %2d: %s (%v)\n", s, name, loco)
		}
		return
	}

	name := args[0]
	species := bitmon.SpeciesCyberLizard
	if len(args) >= 2 {
		if id, err := strconv.Atoi(args[1]); err == nil && id >= 1 && id <= 255 {
			species = bitmon.SpeciesID(id)
		}
	}

	outFile := fmt.Sprintf("%s.bitmon", strings.ToLower(name))
	if len(args) >= 3 {
		outFile = args[2]
	}

	pet := bitmon.New(name, species)
	if err := transport.SaveToFile(outFile, pet); err != nil {
		fmt.Printf("Erro ao salvar: %v\n", err)
		return
	}

	fmt.Printf("✨ Bitmon '%s' nasceu com sucesso!\n", pet.Name)
	fmt.Printf("📁 Arquivo gerado: %s (%d bytes)\n", outFile, bitmon.BinaryPacketSize)
	fmt.Printf("🧬 Genesis DNA: %x\n", pet.GenesisDNA)
}

func getPetGrid(pet *bitmon.Bitmon, pose render.Pose) *render.PixelGrid {
	stage := digimon.GetEvolutionStage(pet.Level)
	switch stage {
	case digimon.StageBaby:
		return digimon.BuildBabySprite(pet.GenesisDNA, pet.Health, pose)
	case digimon.StageInTraining:
		return digimon.BuildInTrainingSprite(pet.GenesisDNA, pet.Health, pose)
	default:
		if pet.SpeciesID <= 5 {
			return render.GenerateSprite(pet, pose)
		}
		return shapes.BuildShapeSprite(pet.SpeciesID, pet.GenesisDNA, pet.Health, pose)
	}
}

func renderSideBySide(pet *bitmon.Bitmon, pose render.Pose) {
	grid := getPetGrid(pet, pose)
	spriteLines := strings.Split(strings.TrimRight(grid.RenderToTerminal(), "\n"), "\n")

	statusStr := "Normal (Saudável)"
	switch pet.Health {
	case bitmon.HealthSleeping:
		statusStr = "Dormindo 💤"
	case bitmon.HealthSick:
		statusStr = "Doente 🤒"
	case bitmon.HealthInTransit:
		statusStr = "EM VIAGEM (Transportado) 🚀"
	}

	stage := digimon.GetEvolutionStage(pet.Level)
	stageName, stageScale := stage.Info()

	infoLines := []string{
		fmt.Sprintf("  \033[1;37mNome:\033[0m         %s (Espécie: %s)", pet.Name, pet.SpeciesName()),
		fmt.Sprintf("  \033[1;37mNível:\033[0m        %d (XP: %d) | \033[1;32m%s\033[0m", pet.Level, pet.XP, stageName),
		fmt.Sprintf("  \033[1;37mEscala:\033[0m       %s", stageScale),
		fmt.Sprintf("  \033[1;37mLinhagem:\033[0m     Ramo #%d | Geração: %d", pet.BranchID, pet.Generation),
		fmt.Sprintf("  \033[1;37mDNA Genesis:\033[0m  %x", pet.GenesisDNA),
		fmt.Sprintf("  \033[1;37mFome:\033[0m      [%s] %d%%", progressBar(pet.Hunger, 100, "█", "░"), pet.Hunger),
		fmt.Sprintf("  \033[1;37mEnergia:\033[0m   [%s] %d%%", progressBar(pet.Energy, 100, "█", "░"), pet.Energy),
		fmt.Sprintf("  \033[1;37mFelicidade:\033[0m[%s] %d%%", progressBar(pet.Happiness, 100, "█", "░"), pet.Happiness),
		fmt.Sprintf("  \033[1;37mEstado:\033[0m       %s", statusStr),
	}

	fmt.Println()
	for i := 0; i < len(spriteLines); i++ {
		info := ""
		if i < len(infoLines) {
			info = infoLines[i]
		}
		fmt.Printf("%s%s\n", spriteLines[i], info)
	}
	fmt.Println()
	fmt.Printf("  Nascimento:     %s\n", pet.BirthTime.Local().Format("02/01/2006 15:04:05"))
	fmt.Printf("  Último Cuidado: %s\n", pet.LastCareTime.Local().Format("02/01/2006 15:04:05"))
	fmt.Println()
}

func cmdInspect(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon inspect <arquivo.bitmon>")
		return
	}

	file := args[0]
	pet, err := transport.LoadFromFile(file)
	if err != nil {
		fmt.Printf("Erro ao abrir Bitmon: %v\n", err)
		return
	}

	// Simula a passagem do tempo
	pet.SimulateTimePassage(time.Now().UTC())

	renderSideBySide(pet, render.PoseIdle1)
}

func cmdLive(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon live <arquivo.bitmon>")
		return
	}

	file := args[0]
	pet, err := transport.LoadFromFile(file)
	if err != nil {
		fmt.Printf("Erro ao abrir Bitmon: %v\n", err)
		return
	}

	if pet.Health == bitmon.HealthInTransit {
		fmt.Println("⚠️ Este Bitmon está em viagem! Você não pode interagir com ele nesta máquina.")
		return
	}

	// Canal para captura de comandos de teclado em background
	inputChan := make(chan string)
	go func() {
		reader := bufio.NewReader(os.Stdin)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			inputChan <- strings.TrimSpace(strings.ToLower(line))
		}
	}()

	ticker := time.NewTicker(600 * time.Millisecond)
	defer ticker.Stop()

	frame := 0
	actionMsg := "Pressione uma tecla + ENTER: [A]limentar, [B]rincar, [S]oneca, [Q]sair"

	for {
		// Determina a pose atual
		pose := render.PoseIdle1
		if frame%2 == 1 {
			pose = render.PoseIdle2
		}
		if pet.Health == bitmon.HealthSleeping {
			pose = render.PoseSleeping
		} else if pet.Health == bitmon.HealthSick {
			pose = render.PoseSick
		}

		// Limpa a tela no terminal
		fmt.Print("\033[H\033[2J")
		fmt.Printf(" === BITMON LIVE VIRTUAL PET (%s) ===\n", pet.Name)
		renderSideBySide(pet, pose)
		fmt.Println(" " + actionMsg)
		fmt.Print(" > ")

		select {
		case cmd := <-inputChan:
			switch cmd {
			case "a":
				pet.Feed(25)
				actionMsg = fmt.Sprintf("🍎 Você alimentou %s! (-25 Fome, +10 XP)", pet.Name)
				_ = transport.SaveToFile(file, pet)
			case "b":
				if pet.Health == bitmon.HealthSleeping {
					actionMsg = fmt.Sprintf("💤 %s está dormindo. Acorde-o primeiro!", pet.Name)
				} else {
					pet.Play()
					actionMsg = fmt.Sprintf("🎮 Você brincou com %s! (+15 Felicidade, +25 XP)", pet.Name)
					_ = transport.SaveToFile(file, pet)
				}
			case "s":
				if pet.Health == bitmon.HealthSleeping {
					pet.Health = bitmon.HealthNormal
					actionMsg = fmt.Sprintf("☀️ %s acordou!", pet.Name)
				} else {
					pet.Health = bitmon.HealthSleeping
					actionMsg = fmt.Sprintf("💤 %s foi dormir...", pet.Name)
				}
				pet.Generation++
				_ = transport.SaveToFile(file, pet)
			case "q":
				fmt.Println("\nAté logo!")
				return
			default:
				actionMsg = "Comando inválido. Use [A]limentar, [B]rincar, [S]oneca ou [Q]sair"
			}
		case <-ticker.C:
			frame++
		}
	}
}

func cmdRenderPNG(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon render-png <arquivo.bitmon> [saida.png] [escala (default 16)]")
		return
	}

	file := args[0]
	pet, err := transport.LoadFromFile(file)
	if err != nil {
		fmt.Printf("Erro ao carregar Bitmon: %v\n", err)
		return
	}

	outPath := fmt.Sprintf("%s.png", strings.ToLower(pet.Name))
	if len(args) >= 2 {
		outPath = args[1]
	}

	scale := 16
	if len(args) >= 3 {
		if s, err := strconv.Atoi(args[2]); err == nil && s > 0 {
			scale = s
		}
	}

	grid := getPetGrid(pet, render.PoseIdle1)
	if err := render.SavePNG(outPath, grid, scale); err != nil {
		fmt.Printf("Erro ao exportar PNG: %v\n", err)
		return
	}

	dim := 16 * scale
	fmt.Printf("🖼️  Imagem exportada com sucesso: %s (%dx%d pixels, escala %dx)\n", outPath, dim, dim, scale)
}

func cmdGallery() {
	fmt.Println("\n ===========================================================================")
	fmt.Println("    POKÉDEX ANATOMICAL CATALOG -- OS 14 FORMATOS CORPORAIS DE BITMON")
	fmt.Println(" ===========================================================================")

	dnaSample := [10]byte{0, 2, 4, 6, 8, 10, 12, 14, 16, 18}

	for s := 1; s <= 14; s++ {
		shape := shapes.BodyShape(s)
		name, loco := shape.Info()

		locoName := "Flutuação / Bobbing"
		switch loco {
		case shapes.LocomotionBipedal:
			locoName = "Passos Bípedes"
		case shapes.LocomotionQuadrupedal:
			locoName = "Quatro Apoios / Solo"
		case shapes.LocomotionAquaticWave:
			locoName = "Ondulação Aquática"
		case shapes.LocomotionSerpentine:
			locoName = "Rastejo Senoidal Lateral"
		case shapes.LocomotionWingFlap:
			locoName = "Bater de Asas"
		case shapes.LocomotionMultiSwarm:
			locoName = "Enxame / Múltiplos Núcleos"
		}

		grid := shapes.BuildShapeSprite(bitmon.SpeciesID(s), dnaSample, bitmon.HealthNormal, render.PoseIdle1)
		spriteLines := strings.Split(strings.TrimRight(grid.RenderToTerminal(), "\n"), "\n")

		fmt.Printf("\n ---------------------------------------------------------------------------\n")
		fmt.Printf(" Shape #%2d: \033[1;36m%s\033[0m\n", s, name)
		fmt.Printf(" Locomoção: \033[1;33m%s\033[0m\n", locoName)
		fmt.Println(" ---------------------------------------------------------------------------")

		for i := 0; i < len(spriteLines); i++ {
			fmt.Printf("   %s\n", spriteLines[i])
		}
	}
	fmt.Println("\n ===========================================================================")
}

func cmdEvoDemo(args []string) {
	species := bitmon.SpeciesID(10) // BipedTail (tipo Charmander)
	if len(args) >= 1 {
		if id, err := strconv.Atoi(args[0]); err == nil && id >= 1 && id <= 255 {
			species = bitmon.SpeciesID(id)
		}
	}

	fmt.Println("\n ===========================================================================")
	fmt.Printf("   LINHA EVOLUTIVA DE DIGIMON/V-PET (Espécie #%d)\n", species)
	fmt.Println(" ===========================================================================")

	levels := []struct {
		lvl   uint8
		stage string
		desc  string
	}{
		{1, "Bebê I (Fresh)", "Esfera pura com olhos gigantes de reflexo branco (8x8 px)"},
		{8, "Bebê II (In-Training)", "Esfera com orelhas/chifre e pequenos dentes/patas (12x12 px)"},
		{18, "Criança (Rookie)", "Proporção Chibi com Shape anatômico desabrochado (14x14 px)"},
		{35, "Campeão (Champion)", "Forma madura e predadora em resolução plena (16x16 px)"},
	}

	dna := [10]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	for _, step := range levels {
		pet := &bitmon.Bitmon{
			SpeciesID:  species,
			Name:       "EvoSample",
			Level:      step.lvl,
			Health:     bitmon.HealthNormal,
			GenesisDNA: dna,
		}

		grid := getPetGrid(pet, render.PoseIdle1)
		spriteLines := strings.Split(strings.TrimRight(grid.RenderToTerminal(), "\n"), "\n")

		fmt.Printf("\n ---------------------------------------------------------------------------\n")
		fmt.Printf(" Nível %2d: \033[1;36m%s\033[0m\n", step.lvl, step.stage)
		fmt.Printf(" Design:   \033[1;33m%s\033[0m\n", step.desc)
		fmt.Println(" ---------------------------------------------------------------------------")

		for i := 0; i < len(spriteLines); i++ {
			fmt.Printf("   %s\n", spriteLines[i])
		}
	}
	fmt.Println("\n ===========================================================================")
}

func cmdFeed(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon feed <arquivo.bitmon>")
		return
	}
	file := args[0]
	pet, err := transport.LoadFromFile(file)
	if err != nil {
		fmt.Printf("Erro: %v\n", err)
		return
	}
	if pet.Health == bitmon.HealthInTransit {
		fmt.Println("⚠️ Este Bitmon está em viagem! Você não pode alimentá-lo enquanto estiver fora.")
		return
	}

	pet.Feed(25)
	if err := transport.SaveToFile(file, pet); err != nil {
		fmt.Printf("Erro ao salvar: %v\n", err)
		return
	}
	fmt.Printf("🍎 Você alimentou %s! Fome atual: %d%% (+10 XP)\n", pet.Name, pet.Hunger)
}

func cmdPlay(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon play <arquivo.bitmon>")
		return
	}
	file := args[0]
	pet, err := transport.LoadFromFile(file)
	if err != nil {
		fmt.Printf("Erro: %v\n", err)
		return
	}
	if pet.Health == bitmon.HealthInTransit {
		fmt.Println("⚠️ Este Bitmon está em viagem! Você não pode brincar com ele agora.")
		return
	}

	pet.Play()
	if err := transport.SaveToFile(file, pet); err != nil {
		fmt.Printf("Erro ao salvar: %v\n", err)
		return
	}
	fmt.Printf("🎮 Você brincou com %s! Felicidade: %d%% | Energia: %d%% (+25 XP)\n", pet.Name, pet.Happiness, pet.Energy)
}

func cmdTravel(args []string) {
	if len(args) < 2 {
		fmt.Println("Uso: bitmon travel <arquivo_local.bitmon> <destino_pendrive_ou_tag.bitmon>")
		return
	}
	home := args[0]
	carrier := args[1]

	if err := transport.ExportToCarrier(home, carrier); err != nil {
		fmt.Printf("Erro no transporte: %v\n", err)
		return
	}

	fmt.Printf("🚀 Bitmon exportado para '%s'! O arquivo local '%s' agora está em estado de VIAGEM.\n", carrier, home)
}

func cmdReturn(args []string) {
	if len(args) < 2 {
		fmt.Println("Uso: bitmon return <arquivo_local.bitmon> <origem_pendrive_ou_tag.bitmon>")
		return
	}
	home := args[0]
	carrier := args[1]

	if err := transport.ReturnFromCarrier(home, carrier); err != nil {
		fmt.Printf("Erro no retorno: %v\n", err)
		return
	}

	fmt.Printf("🏠 Bitmon retornou da viagem para '%s'! Status restaurado para Normal.\n", home)
}

func cmdSeedFarm(args []string) {
	dir := "."
	if len(args) >= 1 {
		dir = args[0]
	}

	created, err := farm.SeedFourteenShapes(dir)
	if err != nil {
		fmt.Printf("Erro ao semear fazenda: %v\n", err)
		return
	}

	fmt.Printf("\n✨ Fazenda semeada com sucesso no diretório: %s!\n", dir)
	fmt.Printf("Foram criados %d Bitmons representando os 14 Formatos Anatômicos:\n", len(created))
	for _, f := range created {
		fmt.Printf("  📁 %s (64 bytes)\n", f)
	}
	fmt.Println("\nExecute './bitmon farm' para ver o seu rancho agora!")
}

func cmdFarm(args []string) {
	dir := "."
	if len(args) >= 1 {
		dir = args[0]
	}

	members, err := farm.LoadFarm(dir)
	if err != nil {
		fmt.Printf("Erro ao carregar fazenda: %v\n", err)
		return
	}

	// Exibe o rancho
	fmt.Print(farm.RenderFarmGrid(dir, members))

	if len(members) == 0 {
		return
	}

	fmt.Println(" Ações do Rancho:")
	fmt.Println("   [A] Alimentar Todos os Bichinhos (+25 comida cada)")
	fmt.Println("   [Q] Sair")
	fmt.Print("\n Escolha uma ação: ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	if input == "a" {
		if err := farm.FeedAll(members, 25); err != nil {
			fmt.Printf("Erro ao alimentar fazenda: %v\n", err)
			return
		}
		fmt.Printf("\n🍎 Você espalhou comida no rancho! Todos os %d Bitmons foram alimentados.\n", len(members))
	}
}

func cmdDescribe(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon describe <arquivo.bitmon>")
		return
	}

	file := args[0]
	pet, err := transport.LoadFromFile(file)
	if err != nil {
		fmt.Printf("Erro ao carregar Bitmon: %v\n", err)
		return
	}

	pet.SimulateTimePassage(time.Now().UTC())
	desc := translator.Translate(pet)

	// Exibe o sprite no topo
	renderSideBySide(pet, render.PoseIdle1)

	fmt.Println(" ===========================================================================")
	fmt.Printf("   📖 TRADUÇÃO BIOLÓGICA & LORE DO MONSTRO (%s)\n", pet.Name)
	fmt.Println(" ===========================================================================")
	fmt.Printf(" \033[1;36mArquétipo:\033[0m   %s\n", desc.ShapeName)
	fmt.Printf(" \033[1;36mLocomoção:\033[0m   %s\n", desc.Locomotion)
	fmt.Printf(" \033[1;36mEstágio:\033[0m     %s (Nível %d)\n", desc.StageName, pet.Level)
	fmt.Printf(" \033[1;36mFenótipo:\033[0m    %s\n", desc.ColorTheme)
	fmt.Printf(" \033[1;36mHumor:\033[0m       %s\n", desc.Personality)
	fmt.Println(" ---------------------------------------------------------------------------")
	fmt.Printf(" \033[1;33mBiografia:\033[0m\n   %s\n", desc.BioLore)
	fmt.Println(" ---------------------------------------------------------------------------")
	fmt.Printf(" \033[1;35m🎨 Prompt para IA (Midjourney / Stable Diffusion / DALL-E / 3D):\033[0m\n")
	fmt.Printf("   \033[2m%s\033[0m\n", desc.AIPrompt)
	fmt.Println(" ===========================================================================")
}

func cmdDump(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon dump <arquivo.bitmon> [--json]")
		return
	}
	file := args[0]
	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Printf("Erro ao ler arquivo: %v\n", err)
		return
	}

	if len(args) >= 2 && args[1] == "--json" {
		pet, err := bitmon.Decode(data)
		if err != nil {
			fmt.Printf("Erro ao decodificar: %v\n", err)
			return
		}
		jsonBytes, _ := json.MarshalIndent(pet, "", "  ")
		fmt.Println(string(jsonBytes))
		return
	}

	fmt.Printf("=== HEX DUMP (%d bytes) ===\n", len(data))
	fmt.Println(hex.Dump(data))
}

func cmdPortal(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon portal <arquivo.bitmon> [porta]")
		return
	}

	file := args[0]
	initialPort := 8080
	if len(args) >= 2 {
		if p, err := strconv.Atoi(args[1]); err == nil && p > 0 && p <= 65535 {
			initialPort = p
		}
	}

	pet, err := transport.LoadFromFile(file)
	if err != nil {
		fmt.Printf("Erro ao carregar Bitmon: %v\n", err)
		return
	}

	srv, err := portal.NewServer(file)
	if err != nil {
		fmt.Printf("Erro ao iniciar servidor do portal: %v\n", err)
		return
	}

	listener, actualPort, err := portal.ListenWithFallback(initialPort, 30)
	if err != nil {
		fmt.Printf("Erro ao vincular porta de rede: %v\n", err)
		return
	}
	defer listener.Close()

	if actualPort != initialPort {
		fmt.Printf("\033[1;33m⚠️  Porta %d ocupada. Adaptado automaticamente para a porta %d!\033[0m\n", initialPort, actualPort)
	}

	ip, err := portal.GetLocalIP()
	if err != nil {
		ip = "127.0.0.1"
	}

	portalURL := fmt.Sprintf("http://%s:%d", ip, actualPort)
	qrCode, err := portal.RenderQRToTerminal(portalURL)

	hostName, _ := os.Hostname()
	if hostName == "" {
		hostName = "PC-Node"
	}

	beacon := discovery.NewBeacon(hostName, actualPort, func() []string {
		if p, err := transport.LoadFromFile(file); err == nil {
			return []string{p.Name, fmt.Sprintf("dna:%x", p.GenesisDNA[:4])}
		}
		return []string{pet.Name}
	})
	beaconStarted := false
	if err := beacon.Start(discovery.DefaultDiscoveryPort); err != nil {
		fmt.Printf("\033[1;33m⚠️  Aviso: Não foi possível vincular beacon UDP na porta %d (%v). LAN Discovery desativado.\033[0m\n", discovery.DefaultDiscoveryPort, err)
	} else {
		beaconStarted = true
		defer beacon.Stop()
	}

	fmt.Println()
	fmt.Println("\033[1;36m===============================================================\033[0m")
	fmt.Println("\033[1;33m       🚀 BITMON MOBILE PORTAL & BRIDGE (PC ↔ SMARTPHONE)      \033[0m")
	fmt.Println("\033[1;36m===============================================================\033[0m")
	fmt.Printf(" Monstro: \033[1;32m%s\033[0m (Nível %d | Geração #%d)\n", pet.Name, pet.Level, pet.Generation)
	fmt.Printf(" Arquivo: %s\n", file)
	if beaconStarted {
		fmt.Printf(" 📡 LAN Discovery UDP Beacon ativo na porta :%d\n", discovery.DefaultDiscoveryPort)
	}
	fmt.Println()
	fmt.Println(" Acesse no navegador do seu celular (conectado ao mesmo Wi-Fi):")
	fmt.Printf(" 🔗 URL: \033[1;34m%s\033[0m\n", portalURL)
	fmt.Println()
	fmt.Println(" Ou aponte a câmera do celular para o QR Code abaixo:")
	fmt.Println()
	if err == nil {
		fmt.Print(qrCode)
	} else {
		fmt.Printf(" (Não foi possível gerar QR Code: %v)\n", err)
	}
	fmt.Println("\033[1;36m===============================================================\033[0m")
	fmt.Printf(" Servidor escutando em :%d. Pressione Ctrl+C para encerrar.\n", actualPort)
	fmt.Println("\033[1;36m===============================================================\033[0m")
	fmt.Println()

	if err := http.Serve(listener, srv); err != nil {
		fmt.Printf("Servidor encerrado: %v\n", err)
	}
}

func cmdBeam(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon beam <arquivo.bitmon>")
		return
	}

	file := args[0]
	pet, err := transport.LoadFromFile(file)
	if err != nil {
		fmt.Printf("Erro ao carregar Bitmon: %v\n", err)
		return
	}

	data, err := pet.Encode()
	if err != nil {
		fmt.Printf("Erro ao codificar: %v\n", err)
		return
	}

	b64Payload := "bitmon://" + base64.StdEncoding.EncodeToString(data)
	qrCode, err := portal.RenderQRToTerminal(b64Payload)

	fmt.Println()
	fmt.Println("\033[1;35m===============================================================\033[0m")
	fmt.Printf(" 📡 TRANSMISSÃO ÓPTICA PURA (ZERO HTTP / 100%% OFFLINE)\n")
	fmt.Printf(" Monstro: \033[1;37m%s\033[0m (%d bytes binários)\n", pet.Name, len(data))
	fmt.Println("\033[1;35m===============================================================\033[0m")
	fmt.Println(" Como importar no smartphone:")
	fmt.Println(" 1. Abra o Bitmon no celular e toque no botão \033[1;33m[📷 Escanear]\033[0m.")
	fmt.Println(" 2. Aponte a câmera do Bitmon para o código abaixo:")
	fmt.Println()
	if err == nil {
		fmt.Print(qrCode)
	} else {
		fmt.Printf("Erro ao gerar QR: %v\n", err)
	}
	fmt.Println("\033[1;35m===============================================================\033[0m")
	fmt.Printf(" Código Base64: %s\n", base64.StdEncoding.EncodeToString(data))
	fmt.Println("\033[1;35m===============================================================\033[0m")
}

func cmdReceive(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon receive <arquivo.bitmon> [codigo_base64_ou_url]")
		return
	}

	file := args[0]
	payload := ""
	if len(args) >= 2 {
		payload = args[1]
	} else {
		fmt.Print("Cole o código Base64 ou URL exibido no celular: ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			payload = scanner.Text()
		}
	}

	pet, err := transport.ReceivePayload(file, payload)
	if err != nil {
		fmt.Printf("\033[1;31mErro ao receber Bitmon: %v\033[0m\n", err)
		return
	}

	fmt.Println()
	fmt.Println("\033[1;32m🎉 BITMON RECEBIDO COM SUCESSO!\033[0m")
	fmt.Printf(" Monstro: \033[1;37m%s\033[0m | Nível: \033[1;33m%d\033[0m (XP: %d) | Geração: #%d\n", pet.Name, pet.Level, pet.XP, pet.Generation)
	fmt.Printf(" Arquivo atualizado: \033[1;36m%s\033[0m\n", file)
	fmt.Println()
}

func cmdScanLAN() {
	fmt.Println("🔍 Varrendo a rede local (UDP 9999) por nós e criaturas Bitmon...")
	nodes, err := discovery.ScanLAN(discovery.DefaultDiscoveryPort, 1500*time.Millisecond)
	if err != nil {
		fmt.Printf("Erro ao varrer rede: %v\n", err)
		return
	}

	if len(nodes) == 0 {
		fmt.Println("Nenhum nó Bitmon encontrado na rede local.")
		fmt.Println("Dica: Certifique-se de que outro nó está rodando 'bitmon portal <arquivo>' e que a porta UDP 9999 está liberada.")
		return
	}

	fmt.Printf("\n✨ %d nó(s) Bitmon encontrado(s) na rede:\n\n", len(nodes))
	fmt.Printf("  %-18s %-22s %-10s %s\n", "NÓ / DISPOSITIVO", "ENDEREÇO", "PORTA HTTP", "BITMONS RESIDENTES")
	fmt.Printf("  %-18s %-22s %-10s %s\n", "------------------", "----------------------", "----------", "------------------")
	for _, node := range nodes {
		mons := strings.Join(node.Bitmons, ", ")
		if mons == "" {
			mons = "(vazio)"
		}
		fmt.Printf("  %-18s %-22s %-10d %s\n", node.NodeID, node.Address, node.HTTPPort, mons)
	}
	fmt.Println()
}

func cmdLocate(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon locate <nome_ou_id>")
		return
	}
	target := args[0]
	fmt.Printf("📡 Perguntando na rede local: Onde está o Bitmon '%s'?...\n", target)
	found, err := discovery.LocateBitmon(target, discovery.DefaultDiscoveryPort, 2*time.Second)
	if err != nil {
		fmt.Printf("Erro na busca: %v\n", err)
		return
	}
	if found == nil {
		fmt.Printf("❌ Bitmon '%s' não foi encontrado em nenhum dispositivo da rede.\n", target)
		return
	}

	fmt.Println("\n🎉 Bitmon Localizado com Sucesso!")
	fmt.Printf("  Nome / Alvo: %s\n", found.Target)
	fmt.Printf("  Hospedeiro:  %s (%s)\n", found.NodeID, found.Address)
	fmt.Printf("  Portal HTTP: http://%s:%d\n", found.Address, found.HTTPPort)
	fmt.Printf("  Download:    curl -s http://%s:%d/api/raw -o %s.bitmon\n\n", found.Address, found.HTTPPort, strings.ToLower(found.Target))
}

func cmdCloudDrop(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon cloud-drop <arquivo.bitmon> [--server URL] [--ttl minutos]")
		return
	}

	filePath := args[0]
	serverURL := relay.DefaultRelayURL
	ttlMin := 10

	for i := 1; i < len(args); i++ {
		if args[i] == "--server" && i+1 < len(args) {
			serverURL = args[i+1]
			i++
		} else if args[i] == "--ttl" && i+1 < len(args) {
			if v, err := strconv.Atoi(args[i+1]); err == nil && v > 0 {
				ttlMin = v
			}
			i++
		}
	}

	pet, err := transport.LoadFromFile(filePath)
	if err != nil {
		fmt.Printf("Erro ao carregar Bitmon: %v\n", err)
		return
	}

	if pet.Health == bitmon.HealthInTransit {
		fmt.Printf("❌ Atenção: O Bitmon '%s' já está em viagem (bloqueado localmente)!\n", pet.Name)
		return
	}

	rawBytes, err := pet.Encode()
	if err != nil {
		fmt.Printf("Erro ao codificar Bitmon: %v\n", err)
		return
	}

	client := relay.NewClient(serverURL)
	fmt.Printf("☁️  Conectando ao Relay (%s)...\n", serverURL)

	resp, err := client.Deposit(rawBytes, ttlMin)
	if err != nil {
		fmt.Printf("❌ Falha no depósito: %v\n", err)
		return
	}

	// Trava o Bitmon local como HealthInTransit para evitar clonagem
	pet.Health = bitmon.HealthInTransit
	pet.Generation++
	if err := transport.SaveToFile(filePath, pet); err != nil {
		fmt.Printf("⚠️  Aviso: depósito realizado, mas erro ao atualizar status local: %v\n", err)
	}

	fmt.Println("\n🚀 Bitmon Depositado na Nuvem com Sucesso!")
	fmt.Printf("  Criatura:    %s (Nível %d)\n", resp.PetName, resp.Level)
	fmt.Printf("  🔑 CÓDIGO:   %s\n", resp.Code)
	fmt.Printf("  🛡️  CancelKey: %s (guarde caso queira cancelar o depósito)\n", resp.CancelKey)
	fmt.Printf("  ⏳ Validade:  %d minutos (até %s)\n", resp.ExpiresInSec/60, resp.ExpiresAt.Format("15:04:05"))
	fmt.Println("\n💡 Passe o código acima para seu amigo ou use no app celular (mesmo no 4G)!")
}

func cmdCloudClaim(args []string) {
	if len(args) < 1 {
		fmt.Println("Uso: bitmon cloud-claim <codigo> [arquivo_destino] [--server URL]")
		return
	}

	code := args[0]
	destPath := ""
	serverURL := relay.DefaultRelayURL

	for i := 1; i < len(args); i++ {
		if args[i] == "--server" && i+1 < len(args) {
			serverURL = args[i+1]
			i++
		} else if destPath == "" && !strings.HasPrefix(args[i], "--") {
			destPath = args[i]
		}
	}

	client := relay.NewClient(serverURL)
	fmt.Printf("☁️  Resgatando Bitmon da Nuvem com código '%s' (%s)...\n", code, serverURL)

	payload, pet, err := client.Claim(code)
	if err != nil {
		fmt.Printf("❌ Falha no resgate: %v\n", err)
		return
	}

	if destPath == "" {
		destPath = fmt.Sprintf("%s.bitmon", strings.ToLower(pet.Name))
	}

	// Garante status normal e incremento de geração no novo hospedeiro
	pet.Health = bitmon.HealthNormal
	pet.Generation++
	if err := transport.SaveToFile(destPath, pet); err != nil {
		fmt.Printf("❌ Erro ao salvar Bitmon no arquivo %s: %v\n", destPath, err)
		return
	}

	fmt.Println("\n🎉 Bitmon Resgatado da Nuvem com Sucesso!")
	fmt.Printf("  Nome:       %s\n", pet.Name)
	fmt.Printf("  Espécie:    %s\n", pet.SpeciesName())
	fmt.Printf("  Nível:      %d (XP: %d)\n", pet.Level, pet.XP)
	fmt.Printf("  Tamanho:    %d bytes (CRC32 validado)\n", len(payload))
	fmt.Printf("  Arquivo:    %s\n\n", destPath)
}

func cmdCloudCancel(args []string) {
	if len(args) < 2 {
		fmt.Println("Uso: bitmon cloud-cancel <codigo> <cancel_key> [arquivo_destino] [--server URL]")
		return
	}

	code := args[0]
	cancelKey := args[1]
	destPath := ""
	serverURL := relay.DefaultRelayURL

	for i := 2; i < len(args); i++ {
		if args[i] == "--server" && i+1 < len(args) {
			serverURL = args[i+1]
			i++
		} else if destPath == "" && !strings.HasPrefix(args[i], "--") {
			destPath = args[i]
		}
	}

	client := relay.NewClient(serverURL)
	fmt.Printf("☁️  Cancelando depósito '%s'...\n", code)

	_, pet, err := client.Cancel(code, cancelKey)
	if err != nil {
		fmt.Printf("❌ Falha ao cancelar: %v\n", err)
		return
	}

	if destPath == "" {
		destPath = fmt.Sprintf("%s.bitmon", strings.ToLower(pet.Name))
	}

	pet.Health = bitmon.HealthNormal
	if err := transport.SaveToFile(destPath, pet); err != nil {
		fmt.Printf("❌ Erro ao salvar Bitmon cancelado: %v\n", err)
		return
	}

	fmt.Printf("✅ Depósito cancelado! Monstrinho '%s' restaurado com sucesso em '%s'.\n", pet.Name, destPath)
}

func cmdRelayServer(args []string) {
	port := 8082
	if len(args) > 0 {
		if p, err := strconv.Atoi(args[0]); err == nil && p > 0 {
			port = p
		}
	}

	server := relay.NewServer()
	defer server.Close()

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("🚀 Bitmon Cloud Relay ativo na porta %d (%s)\n", port, addr)
	fmt.Printf("📡 Pronto para intermediar trocas de jogadores em redes diferentes / 4G!\n")
	if err := http.ListenAndServe(addr, server.Handler()); err != nil {
		fmt.Printf("Erro no servidor relay: %v\n", err)
	}
}

func main() {
	if len(os.Args) < 2 {
		printBanner()
		fmt.Println("Comandos disponíveis:")
		fmt.Println("  bitmon create <nome> [especie] [arquivo]  Cria um novo Bitmon")
		fmt.Println("  bitmon inspect <arquivo.bitmon>          Inspeciona com Pixel Art em Alta Definição")
		fmt.Println("  bitmon describe <arquivo.bitmon>         Traduz o monstro em biografia/lore e prompt para IA")
		fmt.Println("  bitmon live <arquivo.bitmon>             Modo virtual pet animado interativo")
		fmt.Println("  bitmon portal <arquivo.bitmon> [porta]   Inicia Portal Web Local e QR Code para celular")
		fmt.Println("  bitmon scan-lan                          Varre a rede local por nós e Bitmons ativos")
		fmt.Println("  bitmon locate <nome_ou_id>               Pergunta na rede local onde está uma criatura")
		fmt.Println("  bitmon cloud-drop <arquivo> [--server]   Deposita Bitmon na nuvem e gera código de troca")
		fmt.Println("  bitmon cloud-claim <codigo> [destino]    Resgata Bitmon da nuvem pelo código (4G / Internet)")
		fmt.Println("  bitmon cloud-cancel <cod> <key> [dest]   Cancela depósito e recupera o monstrinho")
		fmt.Println("  bitmon relay [porta]                     Inicia servidor de relay local (padrão :8082)")
		fmt.Println("  bitmon beam <arquivo.bitmon>             Exibe QR Code puro 100% offline dos 64 bytes")
		fmt.Println("  bitmon receive <arquivo.bitmon> [b64]    Restaura no PC via código QR / Base64 do celular")
		fmt.Println("  bitmon farm [diretorio]                  Modo Digi-Farm / Rancho Virtual com todos os Bitmons")
		fmt.Println("  bitmon seed-farm [diretorio]             Gera 14 Bitmons cobrindo todos os formatos anatômicos")
		fmt.Println("  bitmon gallery                           Exibe catálogo com os 14 formatos corporais")
		fmt.Println("  bitmon evo-demo [especie]                Demonstra linha evolutiva no estilo Digimon")
		fmt.Println("  bitmon render-png <arquivo> [out] [scale] Exporta para imagem PNG")
		fmt.Println("  bitmon feed <arquivo.bitmon>             Alimenta o monstrinho")
		fmt.Println("  bitmon play <arquivo.bitmon>             Brinca e ganha XP")
		fmt.Println("  bitmon travel <home> <carrier>           Exporta para pendrive/tag (em viagem)")
		fmt.Println("  bitmon return <home> <carrier>           Retorna da viagem para o PC")
		fmt.Println("  bitmon dump <arquivo.bitmon> [--json]    Exibe o hex bruto de 64 bytes ou JSON")
		return
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "create":
		cmdCreate(args)
	case "inspect":
		cmdInspect(args)
	case "describe":
		cmdDescribe(args)
	case "gallery":
		cmdGallery()
	case "evo-demo":
		cmdEvoDemo(args)
	case "live":
		cmdLive(args)
	case "portal":
		cmdPortal(args)
	case "scan-lan":
		cmdScanLAN()
	case "locate":
		cmdLocate(args)
	case "cloud-drop":
		cmdCloudDrop(args)
	case "cloud-claim":
		cmdCloudClaim(args)
	case "cloud-cancel":
		cmdCloudCancel(args)
	case "relay":
		cmdRelayServer(args)
	case "beam":
		cmdBeam(args)
	case "receive":
		cmdReceive(args)
	case "farm":
		cmdFarm(args)
	case "seed-farm":
		cmdSeedFarm(args)
	case "render-png":
		cmdRenderPNG(args)
	case "feed":
		cmdFeed(args)
	case "play":
		cmdPlay(args)
	case "travel":
		cmdTravel(args)
	case "return":
		cmdReturn(args)
	case "dump":
		cmdDump(args)
	default:
		fmt.Printf("Comando desconhecido: %s\n", command)
	}
}
