package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type item struct {
	title, desc string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title + " " + i.desc }

// --- Constantes y Estilos Base ---
const (
	PaneSearch = iota
	PaneSidebar
	PaneMain
)

var (
	// Colores
	primaryColor   = lipgloss.Color("#00BFFF") // Cyan claro
	inactiveColor  = lipgloss.Color("#555555")
	focusBorder    = lipgloss.Color("#00BFFF")
	unfocusBorder  = lipgloss.Color("#444444")

	// Estilos de Bordes
	paneStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(unfocusBorder)

	focusedPaneStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(focusBorder)
)

type model struct {
	width, height int
	activePane    int // Controla qué panel tiene el teclado (Search, Sidebar, Main)

	// Componentes
	searchBar textinput.Model
	mainList  list.Model
	progBar   progress.Model

	// Estado del Sidebar
	sidebarItems []string
	sidebarIndex int

	// Estado del Reproductor
	isPlaying bool
	volume    int // 0 a 100
}

func initialModel() model {
	// 1. Configurar Buscador
	ti := textinput.New()
	ti.Placeholder = "Buscar canciones, artistas, álbumes..."
	ti.Prompt = " 🔍 "
	ti.Focus() // Empieza enfocado

	// 2. Configurar Sidebar
	menu := []string{"Albums", "Songs", "Artists", "Playlists"}

	// 3. Configurar Main Content (Lista Dummy)
	items := []list.Item{
		item{title: "Never Gonna Give You Up", desc: "Rick Astley"},
		item{title: "T.N.T.", desc: "AC/DC"},
		item{title: "Thunderstruck", desc: "AC/DC"},
	}
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)

	// 4. Configurar Barra de progreso
	p := progress.New(progress.WithSolidFill(string(primaryColor)))

	return model{
		activePane:   PaneSearch,
		searchBar:    ti,
		mainList:     l,
		progBar:      p,
		sidebarItems: menu,
		sidebarIndex: 0,
		isPlaying:    true,
		volume:       80,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Matemáticas del Layout
		// Navbar: 3 lineas (1 texto + 2 bordes)
		// Bottom: 5 lineas (controles + progreso + bordes)
		middleHeight := m.height - 3 - 5

		m.mainList.SetSize(m.width-20-4, middleHeight-2) // 20 de sidebar, 4 de bordes
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "tab":
			// Cambiar el foco cíclicamente
			m.activePane = (m.activePane + 1) % 3
			if m.activePane == PaneSearch {
				m.searchBar.Focus()
			} else {
				m.searchBar.Blur()
			}
			return m, nil
		}

		// Enviar eventos de teclado solo al panel activo
		switch m.activePane {
		case PaneSearch:
			m.searchBar, cmd = m.searchBar.Update(msg)
			cmds = append(cmds, cmd)

		case PaneSidebar:
			switch msg.String() {
			case "up", "k":
				if m.sidebarIndex > 0 {
					m.sidebarIndex--
				}
			case "down", "j":
				if m.sidebarIndex < len(m.sidebarItems)-1 {
					m.sidebarIndex++
				}
			}

		case PaneMain:
			m.mainList, cmd = m.mainList.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m model) View() string {
	if m.width == 0 {
		return "Inicializando..."
	}

	// Helpers para saber qué panel renderizar con color destacado
	getPaneStyle := func(pane int) lipgloss.Style {
		if m.activePane == pane {
			return focusedPaneStyle
		}
		return paneStyle
	}

	// --- 1. NAVBAR (Top) ---
	navStyle := getPaneStyle(PaneSearch).Width(m.width - 2).Height(1)
	navbar := navStyle.Render(m.searchBar.View())

	// --- 2. MIDDLE (Sidebar + Main) ---
	middleHeight := m.height - lipgloss.Height(navbar) - 5 // -5 por el bottom bar

	// Sidebar
	var sidebarBuilder strings.Builder
	for i, item := range m.sidebarItems {
		if i == m.sidebarIndex && m.activePane == PaneSidebar {
			sidebarBuilder.WriteString(lipgloss.NewStyle().Foreground(primaryColor).Bold(true).Render("▶ " + item + "\n"))
		} else if i == m.sidebarIndex {
			sidebarBuilder.WriteString(lipgloss.NewStyle().Bold(true).Render("  " + item + "\n"))
		} else {
			sidebarBuilder.WriteString("  " + item + "\n")
		}
	}

	sideStyle := getPaneStyle(PaneSidebar).Width(20).Height(middleHeight)
	sidebarView := sideStyle.Render(sidebarBuilder.String())

	// Main Content
	mainContentStyle := getPaneStyle(PaneMain).Width(m.width - 20 - 4).Height(middleHeight)
	mainView := mainContentStyle.Render(m.mainList.View())

	// Unir Sidebar y Main
	middle := lipgloss.JoinHorizontal(lipgloss.Top, sidebarView, mainView)

	// --- 3. BOTTOM BAR (Player) ---
	playIcon := "▶"
	if m.isPlaying {
		playIcon = "⏸"
	}

	controls := fmt.Sprintf("  ⏮   %s   ⏭   |   🔉 %d%%   |   Shuffle: Off   |   Repeat: All  ", playIcon, m.volume)
	songInfo := "Now Playing: T.N.T. - AC/DC"

	// Layout interno del bottom bar
	topRow := lipgloss.JoinHorizontal(lipgloss.Bottom,
		lipgloss.NewStyle().Width(m.width/2).Align(lipgloss.Left).Render(songInfo),
		lipgloss.NewStyle().Width(m.width/2-2).Align(lipgloss.Right).Render(controls),
	)

	progressBar := m.progBar.ViewAs(0.35) // Simula un 35% de progreso

	playerContent := lipgloss.JoinVertical(lipgloss.Left, topRow, "\n", progressBar)
	playerView := paneStyle.BorderForeground(primaryColor).Width(m.width - 2).Render(playerContent)

	// --- RENDER FINAL ---
	return lipgloss.JoinVertical(lipgloss.Left,
		navbar,
		middle,
		playerView,
	)
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
