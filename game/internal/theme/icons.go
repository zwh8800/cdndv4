package theme

type Icons struct {
	Player    string
	Enemy     string
	NPC       string
	Companion string
	Sword     string
	Shield    string
	Potion    string
	Scroll    string
	Gold      string
	Heart     string
	Star      string
	Skull     string
	Door      string
	Stairs    string
	Up        string
	Down      string
	Left      string
	Right     string
	Check     string
	Cross     string
	Warning   string
	Info      string
	Floor     string
	Wall      string
	Water     string
	Tree      string
	Mountain  string
}

func DefaultIcons() Icons {
	return Icons{
		Player:    "\u2694",
		Enemy:     "\u2620",
		NPC:       "\u263A",
		Companion: "\u2665",
		Sword:     "\u2694",
		Shield:    "\u26E8",
		Potion:    "\u2697",
		Scroll:    "\u2709",
		Gold:      "\u25C9",
		Heart:     "\u2665",
		Star:      "\u2605",
		Skull:     "\u2620",
		Door:      "\u25A3",
		Stairs:    "\u25B9",
		Up:        "\u25B2",
		Down:      "\u25BC",
		Left:      "\u25C0",
		Right:     "\u25B6",
		Check:     "\u2713",
		Cross:     "\u2717",
		Warning:   "\u26A0",
		Info:      "\u2139",
		Floor:     "\u00B7",
		Wall:      "\u2588",
		Water:     "\u2248",
		Tree:      "\u2660",
		Mountain:  "\u25B2",
	}
}
