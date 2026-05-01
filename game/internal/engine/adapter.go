package engine

import (
	"context"

	"github.com/zwh8800/cdndv4/dnd-core/pkg/engine"
	"github.com/zwh8800/cdndv4/dnd-core/pkg/model"
)

type Adapter struct {
	eng *engine.Engine
}

func New(cfg engine.Config) (*Adapter, error) {
	eng, err := engine.New(cfg)
	if err != nil {
		return nil, err
	}
	return &Adapter{eng: eng}, nil
}

func (a *Adapter) Close() error {
	return a.eng.Close()
}

func (a *Adapter) Engine() *engine.Engine {
	return a.eng
}

func (a *Adapter) CreateGame(name string) (model.ID, error) {
	result, err := a.eng.NewGame(context.Background(), engine.NewGameRequest{
		Name: name,
	})
	if err != nil {
		return "", err
	}
	return result.Game.ID, nil
}

func (a *Adapter) LoadGame(gameID model.ID) (*engine.GameInfo, error) {
	result, err := a.eng.LoadGame(context.Background(), engine.LoadGameRequest{
		GameID: gameID,
	})
	if err != nil {
		return nil, err
	}
	return result.Game, nil
}

func (a *Adapter) SaveGame(gameID model.ID) error {
	return a.eng.SaveGame(context.Background(), engine.SaveGameRequest{
		GameID: gameID,
	})
}

func (a *Adapter) ListGames() ([]engine.GameSummary, error) {
	return a.eng.ListGames(context.Background(), engine.ListGamesRequest{})
}

func (a *Adapter) CreatePC(gameID model.ID, name, race, class string, abilities model.AbilityScores) (model.ID, error) {
	result, err := a.eng.CreatePC(context.Background(), engine.CreatePCRequest{
		GameID: gameID,
		PC: &engine.PlayerCharacterInput{
			Name:          name,
			Race:          race,
			Class:         class,
			Level:         1,
			AbilityScores: engine.AbilityScoresInput(abilities),
		},
	})
	if err != nil {
		return "", err
	}
	return result.Actor.ID, nil
}

func (a *Adapter) GetPC(gameID, pcID model.ID) (*engine.PlayerCharacterInfo, error) {
	result, err := a.eng.GetPC(context.Background(), engine.GetPCRequest{
		GameID: gameID,
		PCID:   pcID,
	})
	if err != nil {
		return nil, err
	}
	return result.PC, nil
}

func (a *Adapter) GetActor(gameID, actorID model.ID) (*engine.ActorInfo, error) {
	result, err := a.eng.GetActor(context.Background(), engine.GetActorRequest{
		GameID:  gameID,
		ActorID: actorID,
	})
	if err != nil {
		return nil, err
	}
	return result.Actor, nil
}

func (a *Adapter) UpdateActor(gameID, actorID model.ID, update engine.ActorUpdate) error {
	return a.eng.UpdateActor(context.Background(), engine.UpdateActorRequest{
		GameID:  gameID,
		ActorID: actorID,
		Update:  update,
	})
}

func (a *Adapter) ListActors(gameID model.ID) ([]engine.ActorInfo, error) {
	result, err := a.eng.ListActors(context.Background(), engine.ListActorsRequest{
		GameID: gameID,
	})
	if err != nil {
		return nil, err
	}
	return result.Actors, nil
}

func (a *Adapter) StartCombat(gameID, sceneID model.ID, participantIDs []model.ID) (*engine.CombatInfo, error) {
	result, err := a.eng.StartCombat(context.Background(), engine.StartCombatRequest{
		GameID:         gameID,
		SceneID:        sceneID,
		ParticipantIDs: participantIDs,
	})
	if err != nil {
		return nil, err
	}
	return result.Combat, nil
}

func (a *Adapter) EndCombat(gameID model.ID) error {
	return a.eng.EndCombat(context.Background(), engine.EndCombatRequest{
		GameID: gameID,
	})
}

func (a *Adapter) NextTurn(gameID model.ID) (*engine.CombatInfo, error) {
	result, err := a.eng.NextTurn(context.Background(), engine.NextTurnRequest{
		GameID: gameID,
	})
	if err != nil {
		return nil, err
	}
	return result.Combat, nil
}

func (a *Adapter) GetCurrentTurn(gameID model.ID) (*engine.TurnInfo, error) {
	return a.eng.GetCurrentTurn(context.Background(), engine.GetCurrentTurnRequest{
		GameID: gameID,
	})
}

func (a *Adapter) ExecuteAttack(gameID, attackerID, targetID model.ID, attack engine.AttackInput) (*engine.AttackResult, error) {
	result, err := a.eng.ExecuteAttack(context.Background(), engine.ExecuteAttackRequest{
		GameID:     gameID,
		AttackerID: attackerID,
		TargetID:   targetID,
		Attack:     attack,
	})
	if err != nil {
		return nil, err
	}
	return result.AttackResult, nil
}

func (a *Adapter) ExecuteAction(gameID, actorID model.ID, action engine.ActionInput) (*engine.ActionResult, error) {
	result, err := a.eng.ExecuteAction(context.Background(), engine.ExecuteActionRequest{
		GameID:  gameID,
		ActorID: actorID,
		Action:  action,
	})
	if err != nil {
		return nil, err
	}
	return result.ActionResult, nil
}

func (a *Adapter) MoveActor(gameID, actorID model.ID, to model.Point) (*engine.MoveResult, error) {
	result, err := a.eng.MoveActor(context.Background(), engine.MoveActorRequest{
		GameID:  gameID,
		ActorID: actorID,
		To:      to,
	})
	if err != nil {
		return nil, err
	}
	return result.MoveResult, nil
}

func (a *Adapter) CastSpell(gameID, casterID model.ID, spell engine.SpellInput) (*engine.SpellResult, error) {
	return a.eng.CastSpell(context.Background(), engine.CastSpellRequest{
		GameID:   gameID,
		CasterID: casterID,
		Spell:    spell,
	})
}

func (a *Adapter) GetSpellSlots(gameID, casterID model.ID) (*engine.SpellSlotsInfo, error) {
	result, err := a.eng.GetSpellSlots(context.Background(), engine.GetSpellSlotsRequest{
		GameID:   gameID,
		CasterID: casterID,
	})
	if err != nil {
		return nil, err
	}
	return result.Info, nil
}

func (a *Adapter) PerformAbilityCheck(gameID, actorID model.ID, ability model.Ability, dc int) (*engine.AbilityCheckResult, error) {
	return a.eng.PerformAbilityCheck(context.Background(), engine.AbilityCheckRequest{
		GameID:  gameID,
		ActorID: actorID,
		Ability: ability,
		DC:      dc,
	})
}

func (a *Adapter) PerformSkillCheck(gameID, actorID model.ID, skill model.Skill, dc int) (*engine.SkillCheckResult, error) {
	return a.eng.PerformSkillCheck(context.Background(), engine.SkillCheckRequest{
		GameID:  gameID,
		ActorID: actorID,
		Skill:   skill,
		DC:      dc,
	})
}

func (a *Adapter) PerformSavingThrow(gameID, actorID model.ID, ability model.Ability, dc int) (*engine.SavingThrowResult, error) {
	return a.eng.PerformSavingThrow(context.Background(), engine.SavingThrowRequest{
		GameID:  gameID,
		ActorID: actorID,
		Ability: ability,
		DC:      dc,
	})
}

func (a *Adapter) CreateScene(gameID model.ID, name, description string, sceneType model.SceneType) (model.ID, error) {
	result, err := a.eng.CreateScene(context.Background(), engine.CreateSceneRequest{
		GameID:      gameID,
		Name:        name,
		Description: description,
		SceneType:   sceneType,
	})
	if err != nil {
		return "", err
	}
	return result.Scene.ID, nil
}

func (a *Adapter) GetScene(gameID, sceneID model.ID) (*engine.SceneInfo, error) {
	return a.eng.GetScene(context.Background(), engine.GetSceneRequest{
		GameID:  gameID,
		SceneID: sceneID,
	})
}

func (a *Adapter) SetCurrentScene(gameID, sceneID model.ID) error {
	return a.eng.SetCurrentScene(context.Background(), engine.SetCurrentSceneRequest{
		GameID:  gameID,
		SceneID: sceneID,
	})
}

func (a *Adapter) GetCurrentScene(gameID model.ID) (*engine.SceneInfo, error) {
	return a.eng.GetCurrentScene(context.Background(), engine.GetCurrentSceneRequest{
		GameID: gameID,
	})
}

func (a *Adapter) GetSceneActors(gameID, sceneID model.ID) ([]engine.SceneActorInfo, error) {
	result, err := a.eng.GetSceneActors(context.Background(), engine.GetSceneActorsRequest{
		GameID:  gameID,
		SceneID: sceneID,
	})
	if err != nil {
		return nil, err
	}
	return result.Actors, nil
}

func (a *Adapter) MoveActorToScene(gameID, actorID, sceneID model.ID) error {
	_, err := a.eng.MoveActorToScene(context.Background(), engine.MoveActorToSceneRequest{
		GameID:  gameID,
		ActorID: actorID,
		SceneID: sceneID,
	})
	return err
}

func (a *Adapter) AddItem(gameID, actorID model.ID, item engine.ItemInput) (*engine.InventoryResult, error) {
	return a.eng.AddItem(context.Background(), engine.AddItemRequest{
		GameID:  gameID,
		ActorID: actorID,
		Item:    &item,
	})
}

func (a *Adapter) RemoveItem(gameID, actorID, itemID model.ID, quantity int) (*engine.InventoryResult, error) {
	return a.eng.RemoveItem(context.Background(), engine.RemoveItemRequest{
		GameID:   gameID,
		ActorID:  actorID,
		ItemID:   itemID,
		Quantity: quantity,
	})
}

func (a *Adapter) GetInventory(gameID, actorID model.ID) (*engine.InventoryInfo, error) {
	return a.eng.GetInventory(context.Background(), engine.GetInventoryRequest{
		GameID:  gameID,
		ActorID: actorID,
	})
}

func (a *Adapter) EquipItem(gameID, actorID, itemID model.ID, slot model.EquipmentSlot) (*engine.EquipResult, error) {
	return a.eng.EquipItem(context.Background(), engine.EquipItemRequest{
		GameID:  gameID,
		ActorID: actorID,
		ItemID:  itemID,
		Slot:    slot,
	})
}

func (a *Adapter) UnequipItem(gameID, actorID model.ID, slot model.EquipmentSlot) (*engine.EquipResult, error) {
	return a.eng.UnequipItem(context.Background(), engine.UnequipItemRequest{
		GameID:  gameID,
		ActorID: actorID,
		Slot:    slot,
	})
}

func (a *Adapter) ListRaces() ([]engine.RaceInfo, error) {
	result, err := a.eng.ListRaces(context.Background(), engine.ListRacesRequest{})
	if err != nil {
		return nil, err
	}
	return result.Races, nil
}

func (a *Adapter) GetRace(name string) (*engine.RaceInfo, error) {
	result, err := a.eng.GetRace(context.Background(), engine.GetRaceRequest{Name: name})
	if err != nil {
		return nil, err
	}
	return &result.Race, nil
}

func (a *Adapter) ListClasses() ([]engine.ClassDefinitionInfo, error) {
	result, err := a.eng.ListClasses(context.Background(), engine.ListClassesRequest{})
	if err != nil {
		return nil, err
	}
	return result.Classes, nil
}

func (a *Adapter) GetClass(id model.ClassID) (*engine.ClassDefinitionInfo, error) {
	result, err := a.eng.GetClass(context.Background(), engine.GetClassRequest{ID: id})
	if err != nil {
		return nil, err
	}
	return &result.Class, nil
}

func (a *Adapter) ListBackgrounds() ([]engine.BackgroundInfo, error) {
	result, err := a.eng.ListBackgrounds(context.Background(), engine.ListBackgroundsRequest{})
	if err != nil {
		return nil, err
	}
	return result.Backgrounds, nil
}

func (a *Adapter) ListSpells() ([]engine.SpellInfo, error) {
	result, err := a.eng.ListSpells(context.Background(), engine.ListSpellsRequest{})
	if err != nil {
		return nil, err
	}
	return result.Spells, nil
}

func (a *Adapter) GetStateSummary(gameID model.ID) (*engine.StateSummary, error) {
	return a.eng.GetStateSummary(context.Background(), gameID)
}

func (a *Adapter) GetActorSheet(gameID, actorID model.ID) (*engine.ActorSheet, error) {
	return a.eng.GetActorSheet(context.Background(), gameID, actorID)
}

func (a *Adapter) GetCombatSummary(gameID model.ID) (*engine.CombatSummary, error) {
	return a.eng.GetCombatSummary(context.Background(), gameID)
}

func (a *Adapter) SetPhase(gameID model.ID, phase model.Phase, reason string) (*engine.PhaseTransitionResult, error) {
	return a.eng.SetPhase(context.Background(), gameID, phase, reason)
}

func (a *Adapter) GetPhase(gameID model.ID) (model.Phase, error) {
	return a.eng.GetPhase(context.Background(), gameID)
}

func (a *Adapter) GetAllowedOperations(gameID model.ID) ([]engine.Operation, error) {
	return a.eng.GetAllowedOperations(context.Background(), gameID)
}

func (a *Adapter) CreateQuest(gameID model.ID, name, description string, giverID model.ID, giverName string, objectives []engine.ObjectiveInput) (model.ID, error) {
	result, err := a.eng.CreateQuest(context.Background(), engine.CreateQuestRequest{
		GameID:      gameID,
		Name:        name,
		Description: description,
		GiverID:     giverID,
		GiverName:   giverName,
		Objectives:  objectives,
	})
	if err != nil {
		return "", err
	}
	return result.Quest.ID, nil
}

func (a *Adapter) AcceptQuest(gameID, questID, actorID model.ID) error {
	_, err := a.eng.AcceptQuest(context.Background(), engine.AcceptQuestRequest{
		GameID:  gameID,
		QuestID: questID,
		ActorID: actorID,
	})
	return err
}

func (a *Adapter) ListQuests(gameID model.ID) ([]engine.QuestInfo, error) {
	result, err := a.eng.ListQuests(context.Background(), engine.ListQuestsRequest{
		GameID: gameID,
	})
	if err != nil {
		return nil, err
	}
	return result.Quests, nil
}

func (a *Adapter) ShortRest(gameID model.ID, actorIDs []model.ID) (*engine.RestResult, error) {
	return a.eng.ShortRest(context.Background(), engine.ShortRestRequest{
		GameID:   gameID,
		ActorIDs: actorIDs,
	})
}

func (a *Adapter) StartLongRest(gameID model.ID, actorIDs []model.ID) (*engine.RestResult, error) {
	return a.eng.StartLongRest(context.Background(), engine.StartLongRestRequest{
		GameID:   gameID,
		ActorIDs: actorIDs,
	})
}

func (a *Adapter) EndLongRest(gameID model.ID) (*engine.RestResult, error) {
	return a.eng.EndLongRest(context.Background(), engine.EndLongRestRequest{
		GameID: gameID,
	})
}

func (a *Adapter) StartTravel(gameID model.ID, destination string, pace model.TravelPace, terrain model.TerrainType, distance float64) (*engine.StartTravelResult, error) {
	return a.eng.StartTravel(context.Background(), engine.StartTravelRequest{
		GameID:      gameID,
		Destination: destination,
		Pace:        pace,
		Terrain:     terrain,
		Distance:    distance,
	})
}

func (a *Adapter) AdvanceTravel(gameID model.ID, hours int) (*engine.AdvanceTravelResult, error) {
	return a.eng.AdvanceTravel(context.Background(), engine.AdvanceTravelRequest{
		GameID: gameID,
		Hours:  hours,
	})
}

func (a *Adapter) InteractWithNPC(gameID, npcID model.ID, checkType model.SocialCheckType, ability, profBonus int, hasProf bool) (*engine.InteractWithNPCResult, error) {
	return a.eng.InteractWithNPC(context.Background(), engine.InteractWithNPCRequest{
		GameID:    gameID,
		NPCID:     npcID,
		CheckType: checkType,
		Ability:   ability,
		ProfBonus: profBonus,
		HasProf:   hasProf,
	})
}
