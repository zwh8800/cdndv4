package inventory

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zwh8800/cdndv4/game/internal/components/menulist"
	"github.com/zwh8800/cdndv4/game/internal/engine"
	"github.com/zwh8800/cdndv4/game/internal/state"
	"github.com/zwh8800/cdndv4/game/internal/theme"
)

type tab int

const (
	tabAll tab = iota
	tabWeapons
	tabArmor
	tabConsumables
	tabMagic
)

type InventoryItem struct {
	ID          string
	Name        string
	Description string
	Type        string
	Weight      float64
	Value       int
	Quantity    int
	Equipped    bool
	Rarity      string
}

type SkillInfo struct {
	Value      int
	Proficient bool
}

type SpellSlotInfo struct {
	Total int
	Used  int
}

type CharacterSheet struct {
	Name          string
	Race          string
	Class         string
	Level         int
	AbilityScores map[string]int
	Skills        map[string]SkillInfo
	AC            int
	HP            int
	MaxHP         int
	Speed         int
	Conditions    []string
	SpellSlots    map[int]SpellSlotInfo
}

type Model struct {
	adapter       *engine.Adapter
	gameCtx       *engine.GameContext
	width         int
	height        int
	styles        theme.Styles
	icons         theme.Icons
	items         []InventoryItem
	menuList      *menulist.Model
	activeTab     tab
	showCharSheet bool
	charSheet     CharacterSheet
}

func New(adapter *engine.Adapter, gameCtx *engine.GameContext, width, height int) *Model {
	m := &Model{
		adapter:   adapter,
		gameCtx:   gameCtx,
		width:     width,
		height:    height,
		styles:    theme.DefaultStyles(),
		icons:     theme.DefaultIcons(),
		items:     mockItems(),
		activeTab: tabAll,
		charSheet: mockCharacterSheet(),
	}
	m.menuList = menulist.New("物品栏", m.menuWidth())
	m.updateMenuItems()
	return m
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (state.Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.menuList = menulist.New("物品栏", m.menuWidth())
		m.updateMenuItems()
		return m, nil

	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "1":
			m.activeTab = tabAll
			m.updateMenuItems()
			return m, nil
		case "2":
			m.activeTab = tabWeapons
			m.updateMenuItems()
			return m, nil
		case "3":
			m.activeTab = tabArmor
			m.updateMenuItems()
			return m, nil
		case "4":
			m.activeTab = tabConsumables
			m.updateMenuItems()
			return m, nil
		case "5":
			m.activeTab = tabMagic
			m.updateMenuItems()
			return m, nil
		case "up", "k":
			m.menuList.MoveUp()
			return m, nil
		case "down", "j":
			m.menuList.MoveDown()
			return m, nil
		case "e":
			m.equipSelected()
			return m, nil
		case "u":
			m.unequipSelected()
			return m, nil
		case "d":
			m.dropSelected()
			return m, nil
		case "c":
			m.showCharSheet = !m.showCharSheet
			return m, nil
		case "b", "esc":
			return m, func() tea.Msg {
				return state.SwitchToMsg{State: state.Exploration}
			}
		}
	}
	return m, nil
}

func (m *Model) View() string {
	tabs := m.renderTabs()
	menuView := m.menuList.Render()

	var rightPanel string
	if m.showCharSheet {
		rightPanel = m.renderCharacterSheet()
	} else {
		rightPanel = m.renderItemDetails()
	}

	detailsPanel := m.styles.Panel.
		Width(m.detailsWidth() - 2).
		Height(m.contentHeight()).
		Render(rightPanel)

	main := lipgloss.JoinHorizontal(lipgloss.Top, menuView, detailsPanel)
	statusBar := m.renderStatusBar()

	return lipgloss.JoinVertical(lipgloss.Left, tabs, main, statusBar)
}

func (m *Model) menuWidth() int {
	w := m.width * 3 / 5
	if w < 20 {
		w = 20
	}
	return w
}

func (m *Model) detailsWidth() int {
	return m.width - m.menuWidth()
}

func (m *Model) contentHeight() int {
	h := m.height - 4
	if h < 1 {
		h = 1
	}
	return h
}

func (m *Model) filteredItems() []InventoryItem {
	switch m.activeTab {
	case tabWeapons:
		return filterByType(m.items, "武器")
	case tabArmor:
		return filterByType(m.items, "护甲")
	case tabConsumables:
		return filterByType(m.items, "消耗品")
	case tabMagic:
		return filterByType(m.items, "魔法物品")
	default:
		return m.items
	}
}

func (m *Model) selectedItem() *InventoryItem {
	filtered := m.filteredItems()
	if len(filtered) == 0 {
		return nil
	}
	cursor := m.menuList.Cursor()
	if cursor < 0 || cursor >= len(filtered) {
		return nil
	}
	return &filtered[cursor]
}

func (m *Model) updateMenuItems() {
	filtered := m.filteredItems()
	items := make([]menulist.Item, len(filtered))
	for i, item := range filtered {
		label := item.Name
		if item.Equipped {
			label += " [E]"
		}
		if item.Quantity > 1 {
			label += fmt.Sprintf(" x%d", item.Quantity)
		}
		items[i] = menulist.Item{
			ID:    item.ID,
			Label: label,
		}
	}
	m.menuList.SetItems(items)
}

func (m *Model) equipSelected() {
	item := m.selectedItem()
	if item == nil {
		return
	}
	for i := range m.items {
		if m.items[i].ID == item.ID {
			m.items[i].Equipped = true
			break
		}
	}
	m.updateMenuItems()
}

func (m *Model) unequipSelected() {
	item := m.selectedItem()
	if item == nil {
		return
	}
	for i := range m.items {
		if m.items[i].ID == item.ID {
			m.items[i].Equipped = false
			break
		}
	}
	m.updateMenuItems()
}

func (m *Model) dropSelected() {
	item := m.selectedItem()
	if item == nil {
		return
	}
	for i := range m.items {
		if m.items[i].ID == item.ID {
			if m.items[i].Quantity > 1 {
				m.items[i].Quantity--
			} else {
				m.items = append(m.items[:i], m.items[i+1:]...)
			}
			break
		}
	}
	m.updateMenuItems()
}

func (m *Model) renderTabs() string {
	tabNames := []string{"全部", "武器", "护甲", "消耗品", "魔法物品"}
	var parts []string
	for i, name := range tabNames {
		style := m.styles.Dim
		if tab(i) == m.activeTab {
			style = m.styles.Highlight
		}
		parts = append(parts, style.Render(fmt.Sprintf("[%d] %s", i+1, name)))
	}
	return strings.Join(parts, "  ")
}

func (m *Model) renderStatusBar() string {
	actions := "[E] 装备  [U] 卸下  [D] 丢弃  [C] 角色表  [B] 返回"
	return m.styles.StatusBar.Width(m.width).Render(actions)
}

func (m *Model) renderItemDetails() string {
	item := m.selectedItem()
	if item == nil {
		return m.styles.Dim.Render("没有物品")
	}

	var b strings.Builder
	b.WriteString(m.styles.PanelTitle.Render(item.Name) + "\n\n")
	b.WriteString(fmt.Sprintf("类型:   %s\n", item.Type))
	b.WriteString(fmt.Sprintf("品质: %s\n", item.Rarity))
	b.WriteString(fmt.Sprintf("重量: %.1f 磅\n", item.Weight))
	b.WriteString(fmt.Sprintf("价值:  %d 金币\n", item.Value))
	b.WriteString(fmt.Sprintf("数量:    %d\n", item.Quantity))
	if item.Equipped {
		b.WriteString(m.styles.Success.Render("状态: 已装备") + "\n")
	}
	b.WriteString("\n" + item.Description)

	return b.String()
}

func (m *Model) renderCharacterSheet() string {
	cs := m.charSheet

	var b strings.Builder
	b.WriteString(m.styles.PanelTitle.Render(cs.Name) + "\n")
	b.WriteString(m.styles.Dim.Render(fmt.Sprintf("%s %s 等级 %d", cs.Race, cs.Class, cs.Level)) + "\n\n")

	b.WriteString(m.styles.Highlight.Render("属性值") + "\n")
	abilities := []struct {
		abbrev string
	}{
		{"力量"}, {"敏捷"}, {"体质"}, {"智力"}, {"感知"}, {"魅力"},
	}
	for _, ab := range abilities {
		score := cs.AbilityScores[ab.abbrev]
		mod := abilityModifier(score)
		b.WriteString(fmt.Sprintf("  %s: %d (%+d)\n", ab.abbrev, score, mod))
	}
	b.WriteString("\n")

	b.WriteString(m.styles.Highlight.Render("战斗") + "\n")
	b.WriteString(fmt.Sprintf("  护甲:  %d\n", cs.AC))
	hpStyle := m.styles.Body
	if cs.HP < cs.MaxHP/2 {
		hpStyle = m.styles.Danger
	}
	b.WriteString("  生命:  " + hpStyle.Render(fmt.Sprintf("%d", cs.HP)) + fmt.Sprintf("/%d\n", cs.MaxHP))
	b.WriteString(fmt.Sprintf("  速度: %d 英尺\n", cs.Speed))
	b.WriteString("\n")

	b.WriteString(m.styles.Highlight.Render("状态") + "\n")
	if len(cs.Conditions) == 0 {
		b.WriteString(m.styles.Dim.Render("  无") + "\n")
	} else {
		for _, c := range cs.Conditions {
			b.WriteString(fmt.Sprintf("  - %s\n", c))
		}
	}
	b.WriteString("\n")

	if len(cs.SpellSlots) > 0 {
		b.WriteString(m.styles.Highlight.Render("法术位") + "\n")
		for level := 1; level <= 9; level++ {
			if slot, ok := cs.SpellSlots[level]; ok {
				remaining := slot.Total - slot.Used
				b.WriteString(fmt.Sprintf("  等级 %d: %d/%d\n", level, remaining, slot.Total))
			}
		}
		b.WriteString("\n")
	}

	b.WriteString(m.styles.Highlight.Render("技能") + "\n")
	allSkills := []string{
		"特技", "驯兽", "奥秘", "运动", "欺骗",
		"历史", "洞察", "威吓", "调查", "医药",
		"自然", "察觉", "表演", "说服", "宗教",
		"巧手", "隐匿", "求生",
	}
	for _, skill := range allSkills {
		info, ok := cs.Skills[skill]
		if !ok {
			continue
		}
		profMarker := "  "
		if info.Proficient {
			profMarker = "* "
		}
		b.WriteString(fmt.Sprintf("  %s%s: %+d\n", profMarker, skill, info.Value))
	}

	return b.String()
}

func (m *Model) Items() []InventoryItem {
	return m.items
}

func (m *Model) ActiveTab() tab {
	return m.activeTab
}

func (m *Model) ShowCharSheet() bool {
	return m.showCharSheet
}

func abilityModifier(score int) int {
	diff := score - 10
	if diff >= 0 {
		return diff / 2
	}
	return (diff - 1) / 2
}

func filterByType(items []InventoryItem, itemType string) []InventoryItem {
	var filtered []InventoryItem
	for _, item := range items {
		if item.Type == itemType {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func mockItems() []InventoryItem {
	return []InventoryItem{
		{ID: "1", Name: "长剑", Description: "一把多用途军用武器。1d8挥砍伤害。", Type: "武器", Weight: 3.0, Value: 15, Quantity: 1, Equipped: true, Rarity: "普通"},
		{ID: "2", Name: "锁子甲", Description: "重甲。基础护甲16。隐匿劣势。", Type: "护甲", Weight: 55.0, Value: 75, Quantity: 1, Equipped: true, Rarity: "普通"},
		{ID: "3", Name: "治疗药水", Description: "饮用后恢复2d4+2生命值。", Type: "消耗品", Weight: 0.5, Value: 50, Quantity: 3, Rarity: "普通"},
		{ID: "4", Name: "盾牌 +1", Description: "一面魔法盾牌，提供+3护甲加值。", Type: "护甲", Weight: 6.0, Value: 500, Quantity: 1, Equipped: false, Rarity: "稀有"},
		{ID: "5", Name: "火球术卷轴", Description: "施放火球术（3环塑能法术）。8d6火焰伤害。", Type: "魔法物品", Weight: 0.1, Value: 200, Quantity: 1, Rarity: "稀有"},
		{ID: "6", Name: "匕首", Description: "一把简易近战武器。1d4穿刺。灵巧、轻型、投掷。", Type: "武器", Weight: 1.0, Value: 2, Quantity: 2, Rarity: "普通"},
		{ID: "7", Name: "抗毒剂", Description: "1小时内毒素豁免检定获得优势。", Type: "消耗品", Weight: 0.5, Value: 50, Quantity: 1, Rarity: "普通"},
		{ID: "8", Name: "防护斗篷", Description: "穿戴时护甲和豁免检定+1。", Type: "魔法物品", Weight: 1.0, Value: 500, Quantity: 1, Equipped: false, Rarity: "稀有"},
	}
}

func mockCharacterSheet() CharacterSheet {
	return CharacterSheet{
		Name:  "奥尔德里克·索恩希尔德",
		Race:  "人类",
		Class: "圣骑士",
		Level: 5,
		AbilityScores: map[string]int{
			"力量": 16,
			"敏捷": 10,
			"体质": 14,
			"智力": 8,
			"感知": 12,
			"魅力": 16,
		},
		Skills: map[string]SkillInfo{
			"运动": {Value: 6, Proficient: true},
			"洞察": {Value: 4, Proficient: true},
			"威吓": {Value: 6, Proficient: true},
			"察觉": {Value: 1, Proficient: false},
			"说服": {Value: 6, Proficient: true},
		},
		AC:   18,
		HP:   38,
		MaxHP: 44,
		Speed: 30,
		Conditions: []string{},
		SpellSlots: map[int]SpellSlotInfo{
			1: {Total: 4, Used: 1},
			2: {Total: 2, Used: 0},
		},
	}
}
