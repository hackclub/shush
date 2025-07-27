package main

import (
	"github.com/gliderlabs/ssh"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"log"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"slices"
)

type fileview struct {
	viewport viewport.Model
}

func renderFile(markdown string) (*fileview, error) {
	const width = 78
	vp := viewport.New(width, 20)
	vp.Style = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		PaddingRight(2)
	const glamourGutter = 2
	glamourRenderWidth := width - vp.Style.GetHorizontalFrameSize() - glamourGutter
	renderer, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(glamourRenderWidth),
	)
	if err != nil {
		return nil, err
	}

	str, err := renderer.Render(markdown)
	if err != nil {
		return nil, err
	}

	vp.SetContent(str)

	return &fileview{
		viewport: vp,
	}, nil
}

func (e fileview) Init() tea.Cmd {
	return nil
}

func (e fileview) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return e, tea.Quit
		default:
			var cmd tea.Cmd
			e.viewport, cmd = e.viewport.Update(msg)
			return e, cmd
		}
	default:
		return e, nil
	}
}

func (e fileview) View() string {
	return e.viewport.View() + e.helpView()
}

func (e fileview) helpView() string {
	return ("\n  ↑/↓: Navigate • q: Quit\n")
}

func listDocs() []string {
	var markdown_files []string
	data, err := os.Open("../site/public")
	if err != nil {
		fmt.Errorf("Unable to open directory, %v", err)
	}
	files, err := data.Readdir(0)

	if err != nil {
		fmt.Errorf("Unable to read directory, %v", err)
	}
	for _, file := range files {
		var file_extension = filepath.Ext(file.Name())
		if file_extension == ".md" {
			file_name, _ := strings.CutSuffix(file.Name(), ".md")
			markdown_files = append(markdown_files, file_name)
		}
	}
	fmt.Println("Found markdown files: ", strings.Join(markdown_files, ", "))
	return markdown_files
}

func retrieveDoc(title string) string {
	data, err := os.ReadFile(fmt.Sprintf("../site/public/%s.md", title))
	if err != nil {
		fmt.Errorf("Unable to read file %s with error %v", title, err)
	}
	str_data := string(data)
	return str_data
}

func main() {
	    wd, _ := os.Getwd()
    fmt.Printf("Current working directory: %s\n", wd)
    
    // Check if key exists
    if _, err := os.Stat("id_ed25519"); os.IsNotExist(err) {
        fmt.Printf("SSH key not found at: %s/id_ed25519\n", wd)
        // Try absolute path
        if _, err := os.Stat("/app/server/id_ed25519"); os.IsNotExist(err) {
            fmt.Printf("SSH key not found at: /app/server/id_ed25519\n")
        } else {
            fmt.Printf("SSH key found at: /app/server/id_ed25519\n")
        }
    } else {
        fmt.Printf("SSH key found at: %s/id_ed25519\n", wd)
    }
    
	files := listDocs()
	ssh.Handle(func(s ssh.Session) {
		fmt.Printf("\033[34mALERT:\033[0m %s attempted connection from %s\n", s.User(), s.RemoteAddr())		
		name := s.User()
		var model *fileview
		var err error
		if slices.Contains(files, name){
			model, err = renderFile(retrieveDoc(name))
		} else {
			model, err = renderFile(retrieveDoc("shush"))
		}

		if err != nil {
			fmt.Println("Error initialising fileview")
		}

		if _, err := tea.NewProgram(model, tea.WithOutput(s), tea.WithInput(s)).Run(); err != nil {
			fmt.Println("Error generating fileview", err)
			os.Exit(1)
		}
	})  

	log.Fatal(ssh.ListenAndServe(":2222", nil, ssh.HostKeyFile("id_ed25519")))
}
