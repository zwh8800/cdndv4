package charcreate

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/zwh8800/cdndv4/dnd-core/pkg/model"
	gameengine "github.com/zwh8800/cdndv4/game/internal/engine"
	"github.com/zwh8800/cdndv4/game/internal/state"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type wizardStep uint8

const (
	stepRace wizardStep = iota
	stepClass
	stepAbilities
	stepBackground
	stepName
)

type RaceItem struct {
	Name        string
	Description string
	Speed       int
	Traits      []string
}

type ClassItem struct {
	ID               model.ClassID
	Name             string
	HitDie           int
	PrimaryAbilities []string
	SavingThrows     []string
	Description      string
}

type BackgroundItem struct {
	Name        string
	Description string
	FeatureName string
	FeatureDesc string
}

type Model struct {
	adapter *gameengine.Adapter
	styles  theme.Styles
	icons   theme.Icons

	step   wizardStep
	width  int
	height int

	races         []RaceItem
	selectedRace  int

	classes         []ClassItem
	selectedClass   int

	abilities      model.AbilityScores
	abilityPoints  int
	abilityCursor  int

	backgrounds         []BackgroundItem
	selectedBackground  int

	name   string
	cursor int

	loading bool
	err     error
}

func New(adapter *gameengine.Adapter, width, height int) *Model {
	return &Model{
		adapter:      adapter,
		styles:       theme.DefaultStyles(),
		icons:        theme.DefaultIcons(),
		step:         stepRace,
		width:        width,
		height:       height,
		abilityPoints: 27,
		abilities: model.AbilityScores{
			Strength:     8,
			Dexterity:    8,
			Constitution: 8,
			Intelligence: 8,
			Wisdom:       8,
			Charisma:     8,
		},
	}
}

func (m *Model) Init() tea.Cmd {
	return m.loadRaces()
}

func (m *Model) loadRaces() tea.Cmd {
	return func() tea.Msg {
		races, err := m.adapter.ListRaces()
		if err != nil {
			return loadRacesMsg{err: err}
		}
		items := make([]RaceItem, len(races))
		for i, r := range races {
			items[i] = RaceItem{
				Name:        r.Name,
				Description: r.Description,
				Speed:       r.Speed,
				Traits:      r.Traits,
			}
		}
		return loadRacesMsg{races: items}
	}
}

func (m *Model) loadClasses() tea.Cmd {
	return func() tea.Msg {
		classes, err := m.adapter.ListClasses()
		if err != nil {
			return loadClassesMsg{err: err}
		}
		items := make([]ClassItem, len(classes))
		for i, c := range classes {
			items[i] = ClassItem{
				ID:               c.ID,
				Name:             c.Name,
				HitDie:           c.HitDie,
				PrimaryAbilities: c.PrimaryAbilities,
				SavingThrows:     c.SavingThrows,
				Description:      c.Description,
			}
		}
		return loadClassesMsg{classes: items}
	}
}

func (m *Model) loadBackgrounds() tea.Cmd {
	return func() tea.Msg {
		backgrounds, err := m.adapter.ListBackgrounds()
		if err != nil {
			return loadBackgroundsMsg{err: err}
		}
		items := make([]BackgroundItem, len(backgrounds))
		for i, b := range backgrounds {
			items[i] = BackgroundItem{
				Name:        b.Name,
				Description: b.Description,
				FeatureName: b.FeatureName,
				FeatureDesc: b.FeatureDesc,
			}
		}
		return loadBackgroundsMsg{backgrounds: items}
	}
}

type loadRacesMsg struct {
	races []RaceItem
	err   error
}

type loadClassesMsg struct {
	classes []ClassItem
	err     error
}

type loadBackgroundsMsg struct {
	backgrounds []BackgroundItem
	err         error
}

func (m *Model) Update(msg tea.Msg) (state.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case loadRacesMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.races = msg.races
		return m, nil

	case loadClassesMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.classes = msg.classes
		return m, nil

	case loadBackgroundsMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.backgrounds = msg.backgrounds
		return m, nil

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyPressMsg) (state.Screen, tea.Cmd) {
	key := msg.String()

	switch m.step {
	case stepRace:
		return m.handleRaceKey(key)
	case stepClass:
		return m.handleClassKey(key)
	case stepAbilities:
		return m.handleAbilitiesKey(key)
	case stepBackground:
		return m.handleBackgroundKey(key)
	case stepName:
		return m.handleNameKey(msg)
	}

	return m, nil
}

func (m *Model) handleRaceKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.selectedRace > 0 {
			m.selectedRace--
		}
	case "down", "j":
		if m.selectedRace < len(m.races)-1 {
			m.selectedRace++
		}
	case "enter":
		if len(m.races) > 0 {
			m.step = stepClass
			m.loading = true
			return m, m.loadClasses()
		}
	case "esc", "b":
		return m, func() tea.Msg {
			return state.SwitchToMsg{State: state.Title}
		}
	}
	return m, nil
}

func (m *Model) handleClassKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.selectedClass > 0 {
			m.selectedClass--
		}
	case "down", "j":
		if m.selectedClass < len(m.classes)-1 {
			m.selectedClass++
		}
	case "enter":
		if len(m.classes) > 0 {
			m.step = stepAbilities
		}
	case "esc":
		m.step = stepRace
	}
	return m, nil
}

func (m *Model) handleAbilitiesKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "left", "h":
		if m.abilityCursor > 0 {
			m.abilityCursor--
		}
	case "right", "l":
		if m.abilityCursor < 5 {
			m.abilityCursor++
		}
	case "up", "k":
		m.adjustAbility(1)
	case "down", "j":
		m.adjustAbility(-1)
	case "enter":
		m.step = stepBackground
		m.loading = true
		return m, m.loadBackgrounds()
	case "esc":
		m.step = stepClass
	}
	return m, nil
}

func (m *Model) adjustAbility(delta int) {
	abilities := []*int{
		&m.abilities.Strength,
		&m.abilities.Dexterity,
		&m.abilities.Constitution,
		&m.abilities.Intelligence,
		&m.abilities.Wisdom,
		&m.abilities.Charisma,
	}

	ptr := abilities[m.abilityCursor]
	current := *ptr
	newVal := current + delta

	if newVal < 8 || newVal > 15 {
		return
	}

	cost := pointCost(newVal) - pointCost(current)
	if delta > 0 && cost > m.abilityPoints {
		return
	}

	*ptr = newVal
	m.abilityPoints -= cost
}

func pointCost(score int) int {
	if score <= 13 {
		return score - 8
	}
	return (score - 13) * 2 + 5
}

func (m *Model) handleBackgroundKey(key string) (state.Screen, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.selectedBackground > 0 {
			m.selectedBackground--
		}
	case "down", "j":
		if m.selectedBackground < len(m.backgrounds)-1 {
			m.selectedBackground++
		}
	case "enter":
		if len(m.backgrounds) > 0 {
			m.step = stepName
		}
	case "esc":
		m.step = stepAbilities
	}
	return m, nil
}

func (m *Model) handleNameKey(msg tea.KeyPressMsg) (state.Screen, tea.Cmd) {
	key := msg.String()

	switch key {
	case "enter":
		if m.name != "" {
			return m, m.createCharacter()
		}
	case "esc":
		m.step = stepBackground
	case "backspace":
		if len(m.name) > 0 {
			m.name = m.name[:len(m.name)-1]
		}
	default:
		if len(key) == 1 && key[0] >= 32 && key[0] < 127 {
			m.name += key
		}
	}
	return m, nil
}

func (m *Model) createCharacter() tea.Cmd {
	return func() tea.Msg {
		raceName := m.races[m.selectedRace].Name
		className := string(m.classes[m.selectedClass].ID)

		gameID, err := m.adapter.CreateGame(m.name + "'s Adventure")
		if err != nil {
			return state.GameCreatedMsg{}
		}

		pcID, err := m.adapter.CreatePC(gameID, m.name, raceName, className, m.abilities)
		if err != nil {
			return state.GameCreatedMsg{}
		}

		return state.GameCreatedMsg{
			GameID: string(gameID),
			PCID:   string(pcID),
		}
	}
}

func (m *Model) View() string {
	if m.loading {
		return m.renderLoading()
	}
	if m.err != nil {
		return m.renderError()
	}

	switch m.step {
	case stepRace:
		return m.renderRaceStep()
	case stepClass:
		return m.renderClassStep()
	case stepAbilities:
		return m.renderAbilitiesStep()
	case stepBackground:
		return m.renderBackgroundStep()
	case stepName:
		return m.renderNameStep()
	}

	return ""
}

func (m *Model) renderLoading() string {
	title := m.styles.Title.Render(fmt.Sprintf("%s 角色创建 %s", m.icons.Sword, m.icons.Shield))
	body := m.styles.Body.Render("  加载中...")
	return fmt.Sprintf("%s\n\n%s", title, body)
}

func (m *Model) renderError() string {
	title := m.styles.Title.Render(fmt.Sprintf("%s 角色创建 %s", m.icons.Sword, m.icons.Shield))
	body := m.styles.Danger.Render(fmt.Sprintf("  错误: %v", m.err))
	return fmt.Sprintf("%s\n\n%s", title, body)
}

func abilityModifier(score int) int {
	mod := (score - 10) / 2
	if score < 10 && (score-10)%2 != 0 {
		mod--
	}
	return mod
}
