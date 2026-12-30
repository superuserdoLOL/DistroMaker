package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	distros = []string{
		"Void",
		"CRUX",
		"Alpine",
		"Gentoo",
		"Plan 9",
		"OpenBSD",
		"Source",
		"Open",
	}

	animals = []string{
		"hamster",
		"Crab",
		"Penguin",
		"Tux",
		"Tuz",
		"Pigeon",
		"Seagull",
		"Seal",
		"Frog",
		"Pneumonoultramicroscopicsilicovolcanoconiosis",
	}

	des = []string{
		"None",
		"LXDE",
		"XFCE",
		"MATE",
		"Trinity",
	}

	wms = []string{
		"None",
		"dwm",
		"i3",
		"OpenBox",
		"Fluxbox",
		"Window Maker",
		"IceWM",
	}

	inits = []string{
		"runit",
		"OpenRC",
		"s6",
		"dinit",
	}

	kernels = []string{
		"Linux",
		"Linux Libre",
	}

	gnus = []string{
		"GNU free",
		"GNU Unfree",
	}
)

type Distro struct {
	Base   string
	Animal string
	DE     string
	WM     string
	Init   string
	Kernel string
	GNU    string
}

func (d Distro) FullName() string {
	return fmt.Sprintf("%s %s Linux", d.Base, d.Animal)
}

func generateDistro(rng *rand.Rand) Distro {
	return Distro{
		Base:   distros[rng.Intn(len(distros))],
		Animal: animals[rng.Intn(len(animals))],
		DE:     des[rng.Intn(len(des))],
		WM:     wms[rng.Intn(len(wms))],
		Init:   inits[rng.Intn(len(inits))],
		Kernel: kernels[rng.Intn(len(kernels))],
		GNU:    gnus[rng.Intn(len(gnus))],
	}
}

type palette struct {
	reset      string
	bold       string
	dim        string
	red        string
	green      string
	yellow     string
	blue       string
	magenta    string
	cyan       string
	brightCyan string
	white      string
}

func newPalette(enabled bool) palette {
	if !enabled {
		return palette{}
	}
	return palette{
		reset:      "\033[0m",
		bold:       "\033[1m",
		dim:        "\033[2m",
		red:        "\033[31m",
		green:      "\033[32m",
		yellow:     "\033[33m",
		blue:       "\033[34m",
		magenta:    "\033[35m",
		cyan:       "\033[36m",
		brightCyan: "\033[96m",
		white:      "\033[97m",
	}
}

func isTTY(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func shouldUseColor() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	return isTTY(os.Stdout)
}

func stripANSI(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inEscape := false
	for i := 0; i < len(s); i++ {
		if inEscape {
			if (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') {
				inEscape = false
			}
			continue
		}
		if s[i] == '\033' && i+1 < len(s) && s[i+1] == '[' {
			inEscape = true
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func visibleWidth(s string) int {
	return utf8.RuneCountInString(stripANSI(s))
}

func padRight(s string, width int) string {
	pad := width - visibleWidth(s)
	if pad <= 0 {
		return s
	}
	return s + strings.Repeat(" ", pad)
}

func tuxArt(p palette) []string {
	return []string{
		p.white + "    .--.    " + p.reset,
		p.white + "   |" + p.reset + p.dim + "o" + p.reset + p.yellow + "_" + p.reset + p.dim + "o" + p.reset + p.white + " |   " + p.reset,
		p.white + "   |" + p.reset + p.yellow + ":_/" + p.reset + p.white + " |   " + p.reset,
		p.white + "  //   \\ \\  " + p.reset,
		p.white + " (|     | ) " + p.reset,
		p.yellow + "/'\\_   _/`\\" + p.reset + " ",
		p.yellow + "\\___)=(___/" + p.reset + " ",
	}
}

func styleOptional(val string, p palette, activeColor string) string {
	if val == "None" {
		return p.dim + val + p.reset
	}
	return activeColor + val + p.reset
}

func styleKernel(val string, p palette) string {
	if val == "Linux Libre" {
		return p.green + val + p.reset
	}
	return p.cyan + val + p.reset
}

func styleGNU(val string, p palette) string {
	if val == "GNU free" {
		return p.green + val + p.reset
	}
	return p.yellow + val + p.reset
}

func renderSwatches(p palette) string {
	colors := []string{p.red, p.yellow, p.green, p.cyan, p.brightCyan, p.blue, p.magenta, p.white}
	parts := make([]string, len(colors))
	for i, c := range colors {
		parts[i] = c + "●" + p.reset
	}
	return strings.Join(parts, " ")
}

func renderCard(d Distro, p palette) string {
	art := tuxArt(p)
	artWidth := 0
	for _, line := range art {
		if w := visibleWidth(line); w > artWidth {
			artWidth = w
		}
	}

	fullName := d.FullName()
	dividerLen := utf8.RuneCountInString(fullName)
	if dividerLen < 24 {
		dividerLen = 24
	}
	divider := p.dim + strings.Repeat("─", dividerLen) + p.reset

	info := []string{
		p.dim + "Your New Distro Is..." + p.reset,
		p.bold + p.brightCyan + fullName + p.reset,
		divider,
		p.blue + p.bold + "Desktop Env" + p.reset + p.dim + "  : " + p.reset + styleOptional(d.DE, p, p.white),
		p.blue + p.bold + "Window Mgr " + p.reset + p.dim + "  : " + p.reset + styleOptional(d.WM, p, p.magenta),
		p.blue + p.bold + "Init System" + p.reset + p.dim + "  : " + p.reset + p.cyan + d.Init + p.reset,
		p.blue + p.bold + "Kernel     " + p.reset + p.dim + "  : " + p.reset + styleKernel(d.Kernel, p),
		p.blue + p.bold + "GNU Status " + p.reset + p.dim + "  : " + p.reset + styleGNU(d.GNU, p),
		"",
		renderSwatches(p),
	}

	headerLabel := "DISTRO MAKER"

	const gap = "   "
	const sidePad = 2
	const minInnerWidth = 56

	maxContentWidth := visibleWidth(headerLabel)
	rows := len(info)
	if len(art) > rows {
		rows = len(art)
	}

	rowLines := make([]string, rows)
	for i := 0; i < rows; i++ {
		left := ""
		if i < len(art) {
			left = art[i]
		}
		right := ""
		if i < len(info) {
			right = info[i]
		}
		combined := padRight(left, artWidth) + gap + right
		rowLines[i] = combined
		if w := visibleWidth(combined); w > maxContentWidth {
			maxContentWidth = w
		}
	}

	innerWidth := maxContentWidth + sidePad*2
	if innerWidth < minInnerWidth {
		innerWidth = minInnerWidth
	}

	topBorder := p.cyan + "╭" + strings.Repeat("─", innerWidth) + "╮" + p.reset
	midBorder := p.cyan + "├" + strings.Repeat("─", innerWidth) + "┤" + p.reset
	botBorder := p.cyan + "╰" + strings.Repeat("─", innerWidth) + "╯" + p.reset
	vBar := p.cyan + "│" + p.reset

	padLeft := strings.Repeat(" ", sidePad)
	headerLine := vBar + padRight(padLeft+p.bold+p.white+headerLabel+p.reset, innerWidth) + vBar

	var b strings.Builder
	b.WriteString(topBorder + "\n")
	b.WriteString(headerLine + "\n")
	b.WriteString(midBorder + "\n")
	for _, row := range rowLines {
		content := padLeft + row
		b.WriteString(vBar + padRight(content, innerWidth) + vBar + "\n")
	}
	b.WriteString(botBorder + "\n")
	return b.String()
}

func runAnimation(rng *rand.Rand, p palette) {
	if !isTTY(os.Stdout) {
		return
	}
	frames := 14
	for i := 0; i < frames; i++ {
		d := generateDistro(rng)
		fmt.Printf("\r\033[K%sRolling...%s %s%s%s", p.dim, p.reset, p.cyan, d.FullName(), p.reset)
		delay := time.Duration(35+i*10) * time.Millisecond
		time.Sleep(delay)
	}
	fmt.Print("\r\033[K")
}

func readLine(scanner *bufio.Scanner) (string, bool) {
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

func pickOption(scanner *bufio.Scanner, rng *rand.Rand, p palette, label string, options []string) (string, bool) {
	fmt.Printf("\n%s%s%s\n", p.bold+p.brightCyan, label, p.reset)
	fmt.Printf("  %s0%s) Random\n", p.dim, p.reset)
	for i, opt := range options {
		fmt.Printf("  %s%d%s) %s\n", p.cyan, i+1, p.reset, opt)
	}
	for {
		fmt.Printf("%sSelect [0-%d, blank=Random]: %s", p.dim, len(options), p.reset)
		input, ok := readLine(scanner)
		if !ok {
			return "", false
		}
		if input == "" || input == "0" {
			return options[rng.Intn(len(options))], true
		}
		n, err := strconv.Atoi(input)
		if err == nil && n >= 1 && n <= len(options) {
			return options[n-1], true
		}
		fmt.Printf("%sPlease enter a number from 0 to %d.%s\n", p.red, len(options), p.reset)
	}
}

func customizeDistro(scanner *bufio.Scanner, rng *rand.Rand, p palette) (Distro, bool) {
	var d Distro
	var ok bool
	if d.Base, ok = pickOption(scanner, rng, p, "Base Distro", distros); !ok {
		return d, false
	}
	if d.Animal, ok = pickOption(scanner, rng, p, "Mascot / Animal", animals); !ok {
		return d, false
	}
	if d.DE, ok = pickOption(scanner, rng, p, "Desktop Environment", des); !ok {
		return d, false
	}
	if d.WM, ok = pickOption(scanner, rng, p, "Window Manager", wms); !ok {
		return d, false
	}
	if d.Init, ok = pickOption(scanner, rng, p, "Init System", inits); !ok {
		return d, false
	}
	if d.Kernel, ok = pickOption(scanner, rng, p, "Kernel", kernels); !ok {
		return d, false
	}
	if d.GNU, ok = pickOption(scanner, rng, p, "GNU Status", gnus); !ok {
		return d, false
	}
	return d, true
}

func showFavorites(favorites []Distro, p palette) {
	if len(favorites) == 0 {
		fmt.Printf("%sNo favorites saved yet. Press 'f' to save the current distro.%s\n", p.dim, p.reset)
		return
	}
	fmt.Printf("\n%s%sSaved Favorites (%d)%s\n", p.bold, p.yellow, len(favorites), p.reset)
	for i, d := range favorites {
		fmt.Printf("  %s%d.%s %s%s%s  %s(DE: %s | WM: %s | Init: %s | %s | %s)%s\n",
			p.cyan, i+1, p.reset,
			p.bold+p.white, d.FullName(), p.reset,
			p.dim, d.DE, d.WM, d.Init, d.Kernel, d.GNU, p.reset,
		)
	}
	fmt.Println()
}

func runInteractive(rng *rand.Rand, p palette) {
	scanner := bufio.NewScanner(os.Stdin)
	var favorites []Distro

	roll := func() Distro {
		runAnimation(rng, p)
		return generateDistro(rng)
	}

	printDistro := func(d Distro) {
		fmt.Print(renderCard(d, p))
	}

	current := roll()
	printDistro(current)

	for {
		fmt.Printf("%s[Enter/r]%s Roll  %s[c]%s Customize  %s[f]%s Favorite  %s[l]%s List (%d)  %s[q]%s Quit\n",
			p.cyan, p.reset,
			p.cyan, p.reset,
			p.cyan, p.reset,
			p.cyan, p.reset, len(favorites),
			p.cyan, p.reset,
		)
		fmt.Printf("%s> %s", p.bold+p.cyan, p.reset)

		cmd, ok := readLine(scanner)
		if !ok {
			fmt.Println()
			return
		}

		switch strings.ToLower(cmd) {
		case "", "r":
			current = roll()
			printDistro(current)
		case "c":
			custom, ok := customizeDistro(scanner, rng, p)
			if !ok {
				fmt.Println()
				return
			}
			current = custom
			fmt.Println()
			printDistro(current)
		case "f":
			favorites = append(favorites, current)
			fmt.Printf("%sSaved \"%s\" to favorites (%d total).%s\n", p.green, current.FullName(), len(favorites), p.reset)
		case "l":
			showFavorites(favorites, p)
		case "q", "quit", "exit":
			fmt.Printf("%sEnjoy %s!%s\n", p.dim, current.FullName(), p.reset)
			return
		default:
			fmt.Printf("%sUnknown command %q. Use r, c, f, l, or q.%s\n", p.yellow, cmd, p.reset)
		}
	}
}

func main() {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	p := newPalette(shouldUseColor())
	runInteractive(rng, p)
}
