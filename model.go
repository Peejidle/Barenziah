package main

import (
	"log"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	listView uint = iota
	titleView
	bodyView
)

// noteItem wraps a Note so the list component can display it.
type noteItem struct {
	note Note
}

func (i noteItem) Title() string       { return i.note.Title }
func (i noteItem) Description() string { return "" }
func (i noteItem) FilterValue() string { return i.note.Title }

func toItems(notes []Note) []list.Item {
	items := make([]list.Item, len(notes))
	for i, n := range notes {
		items[i] = noteItem{note: n}
	}
	return items
}

type model struct {
	store     *Store
	state     uint
	list      list.Model
	textarea  textarea.Model
	textinput textinput.Model
	currNote  Note
	width     int
}

func NewModel(store *Store) model {
	notes, err := store.GetNotes()
	if err != nil {
		log.Fatalf("unable to get notes: %v", err)
	}

	ta := textarea.New()
	ta.Prompt = ""

	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false

	l := list.New(toItems(notes), delegate, 0, 0)
	l.Title = "Project Ideas"
	l.Styles.Title = appNameStyle
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new")),
			key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "del")),
		}
	}

	return model{
		store:     store,
		state:     listView,
		list:      l,
		textarea:  ta,
		textinput: textinput.New(),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.list.SetSize(msg.Width, msg.Height)
		m.textarea.SetWidth(msg.Width)

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		switch m.state {
		case listView:
			// While typing in the search box, every key belongs to the list.
			if m.list.FilterState() == list.Filtering {
				break
			}

			switch msg.String() {
			case "n":
				m.currNote = Note{}
				m.textinput.SetValue("")
				m.state = titleView
				return m, m.textinput.Focus()

			case "enter":
				item, ok := m.list.SelectedItem().(noteItem)
				if !ok {
					return m, nil
				}
				m.currNote = item.note
				m.textarea.SetValue(m.currNote.Body)
				m.textarea.CursorEnd()
				m.state = bodyView
				return m, m.textarea.Focus()

			case "d":
				item, ok := m.list.SelectedItem().(noteItem)
				if !ok {
					return m, nil
				}
				if err := m.store.DeleteNote(item.note); err != nil {
					// TODO: handle error instead of quitting
					return m, tea.Quit
				}
				return m.reloadNotes()
			}

		case titleView:
			switch msg.String() {
			case "enter":
				title := m.textinput.Value()
				if title == "" {
					return m, nil
				}
				m.currNote.Title = title
				m.textinput.Blur()
				m.textarea.SetValue("")
				m.state = bodyView
				return m, m.textarea.Focus()

			case "esc":
				m.textinput.Blur()
				m.state = listView
				return m, nil
			}

		case bodyView:
			switch msg.String() {
			case "ctrl+s":
				m.currNote.Body = m.textarea.Value()
				if err := m.store.SaveNote(m.currNote); err != nil {
					// TODO: handle error instead of quitting
					return m, tea.Quit
				}
				m.textarea.Blur()
				m.state = listView
				return m.reloadNotes()

			case "esc":
				m.textarea.Blur()
				m.state = listView
				return m, nil
			}
		}
	}

	// Anything not handled above goes to whichever component is on screen.
	var cmd tea.Cmd
	switch m.state {
	case listView:
		m.list, cmd = m.list.Update(msg)
	case titleView:
		m.textinput, cmd = m.textinput.Update(msg)
	case bodyView:
		m.textarea, cmd = m.textarea.Update(msg)
	}
	return m, cmd
}

// reloadNotes pulls fresh notes from the database into the list.
func (m model) reloadNotes() (tea.Model, tea.Cmd) {
	notes, err := m.store.GetNotes()
	if err != nil {
		// TODO: handle error instead of quitting
		return m, tea.Quit
	}
	return m, m.list.SetItems(toItems(notes))
}
