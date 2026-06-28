package main

import (
	"fmt"
	"log"
	"sync"

	pf "github.com/lalolv/PocketFlowGo"
)

const discoveryStateKey = "discovery_state"

// discoveryFlowState carries the turn-specific data through the PocketFlow graph.
type discoveryFlowState struct {
	UserMessage        string
	IsInit             bool
	TurnNumber         int
	HistorySnapshot    []ChatMessage
	StateSnapshot      map[string]ExtractedField
	SessionSnapshot    SessionState
	CurrentQuestion    *SchemaField
	ExtractionPrompt   string
	ExtractionResponse string
	ChangedKeys        []string
	ActiveModes        []string
	Ready              bool
	ReadinessReason    string
	Missing            []string
	OpenCritical       []string
	NextField          *SchemaField
	NextReason         string
	BotMessage         string
	OutputCard         OutputCard
	Trace              TurnTrace
	Response           ChatResponse
}

var (
	discoveryFlow     *pf.Flow
	discoveryFlowOnce sync.Once
)

func init() {
	discoveryFlowOnce.Do(func() {
		discoveryFlow = buildDiscoveryFlow()
	})
}

func buildDiscoveryFlow() *pf.Flow {
	router := pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			return shared[discoveryStateKey], nil
		},
		func(prepRes any) (any, error) {
			state := prepRes.(*discoveryFlowState)
			if state.IsInit {
				return "init", nil
			}
			return "turn", nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			return execRes.(string), nil
		},
	)

	initPrepare := pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			return shared[discoveryStateKey], nil
		},
		func(prepRes any) (any, error) {
			state := prepRes.(*discoveryFlowState)
			prepareInitTurn(state)
			return state, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			return "default", nil
		},
	)

	turnPrepare := pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			return shared[discoveryStateKey], nil
		},
		func(prepRes any) (any, error) {
			state := prepRes.(*discoveryFlowState)
			prepareUserTurn(state)
			return state, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			return "default", nil
		},
	)

	extractTurn := pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			return shared[discoveryStateKey], nil
		},
		func(prepRes any) (any, error) {
			state := prepRes.(*discoveryFlowState)
			extractTurnState(state)
			return state, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			return "default", nil
		},
	)

	assessTurn := pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			return shared[discoveryStateKey], nil
		},
		func(prepRes any) (any, error) {
			state := prepRes.(*discoveryFlowState)
			assessTurnState(state)
			return state, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			state := prepRes.(*discoveryFlowState)
			if state.IsInit {
				return "intro", nil
			}
			if state.Ready {
				return "ready", nil
			}
			return "ask", nil
		},
	)

	buildIntroReply := pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			return shared[discoveryStateKey], nil
		},
		func(prepRes any) (any, error) {
			state := prepRes.(*discoveryFlowState)
			state.BotMessage = introMessage(state.NextField)
			return state, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			return "default", nil
		},
	)

	buildTurnReply := pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			return shared[discoveryStateKey], nil
		},
		func(prepRes any) (any, error) {
			state := prepRes.(*discoveryFlowState)
			state.BotMessage = buildAssistantReply(state.UserMessage, state.ChangedKeys, state.ActiveModes, state.ReadinessReason, state.Ready, state.NextField)
			return state, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			return "default", nil
		},
	)

	finalizeTurn := pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			return shared[discoveryStateKey], nil
		},
		func(prepRes any) (any, error) {
			state := prepRes.(*discoveryFlowState)
			finalizeTurnState(state)
			return state.Response, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			return "default", nil
		},
	)

	router.On("init").Then(initPrepare).Then(assessTurn)
	router.On("turn").Then(turnPrepare).Then(extractTurn).Then(assessTurn)

	assessTurn.On("intro").Then(buildIntroReply).Then(finalizeTurn)
	assessTurn.On("ready").Then(buildTurnReply).Then(finalizeTurn)
	assessTurn.On("ask").Then(buildTurnReply).Then(finalizeTurn)

	return pf.NewFlow(router)
}

func runDiscoveryPocketFlow(userMessage string) (ChatResponse, error) {
	if discoveryFlow == nil {
		discoveryFlow = buildDiscoveryFlow()
	}
	state := &discoveryFlowState{
		UserMessage: userMessage,
		IsInit:      userMessage == "__INIT__",
	}
	shared := pf.Shared{discoveryStateKey: state}
	if _, err := discoveryFlow.Run(shared); err != nil {
		return ChatResponse{}, err
	}
	return state.Response, nil
}

func processMessage(userMessage string) (ChatResponse, error) {
	return runDiscoveryPocketFlow(userMessage)
}

func prepareInitTurn(state *discoveryFlowState) {
	stateMu.Lock()
	defer stateMu.Unlock()

	state.TurnNumber = sessionState.TurnCount
	state.HistorySnapshot = recentConversationWindow()
	state.StateSnapshot = cloneExtraction(currentExtraction)
	state.SessionSnapshot = sessionState
}

func prepareUserTurn(state *discoveryFlowState) {
	stateMu.Lock()
	defer stateMu.Unlock()

	sessionState.TurnCount++
	sessionState.LastUserTurnAt = nowRFC3339()
	conversationHistory = append(conversationHistory, ChatMessage{Role: "user", Content: state.UserMessage})
	if len(conversationHistory) > 16 {
		conversationHistory = cloneHistory(conversationHistory[len(conversationHistory)-16:])
	}

	state.TurnNumber = sessionState.TurnCount
	state.HistorySnapshot = recentConversationWindow()
	state.StateSnapshot = cloneExtraction(currentExtraction)
	state.SessionSnapshot = sessionState
	if state.SessionSnapshot.CurrentQuestionKey != "" {
		if field, ok := fieldIndex[state.SessionSnapshot.CurrentQuestionKey]; ok {
			copyField := field
			state.CurrentQuestion = &copyField
		}
	}
}

func extractTurnState(state *discoveryFlowState) {
	if state.IsInit {
		return
	}

	state.ExtractionPrompt = buildExtractorPrompt(state.HistorySnapshot, state.StateSnapshot, state.CurrentQuestion, state.SessionSnapshot.ActiveModes, state.SessionSnapshot)
	updates, rawResponse, err := callExtractor(state.ExtractionPrompt)
	if err != nil {
		log.Printf("extractor fallback: %v", err)
		state.ExtractionResponse = rawResponse
		return
	}

	state.ExtractionResponse = rawResponse
	stateMu.Lock()
	mergeExtractionState(updates)
	stateMu.Unlock()
}

func assessTurnState(state *discoveryFlowState) {
	stateMu.Lock()
	defer stateMu.Unlock()

	state.ActiveModes = deriveActiveModes()
	state.Ready, state.ReadinessReason, state.Missing = readinessState(state.ActiveModes)
	state.TurnNumber = sessionState.TurnCount
	state.ChangedKeys = updateFieldStatesLocked(state.TurnNumber, state.ActiveModes)
	state.OpenCritical = openCriticalFieldLabels(state.ActiveModes)

	if !state.Ready {
		state.NextField, state.NextReason = selectNextQuestion(state.ActiveModes)
		if state.NextField != nil {
			markFieldAskedLocked(state.NextField.Key, state.TurnNumber)
			sessionState.CurrentQuestionKey = state.NextField.Key
		} else {
			sessionState.CurrentQuestionKey = ""
		}
	} else {
		sessionState.CurrentQuestionKey = ""
		state.NextField = nil
		state.NextReason = "ready to synthesize"
	}

	sessionState.ActiveModes = append([]string(nil), state.ActiveModes...)
	sessionState.CompletedFields = completedFieldKeys(state.ActiveModes)
	sessionState.IncompleteFields = append([]string(nil), state.Missing...)
	if state.Ready {
		sessionState.Status = "complete"
	} else {
		sessionState.Status = "collecting"
	}

	state.OutputCard = buildOutputCard(state.ActiveModes, state.Missing, state.Ready, state.ReadinessReason)
	if !state.IsInit {
		state.Trace = buildTurnTrace(fmt.Sprintf("turn-%d", state.TurnNumber), state.UserMessage, state.ExtractionPrompt, state.ExtractionResponse, state.ChangedKeys, state.OpenCritical, state.Ready, state.NextField, state.NextReason)
	}
}

func finalizeTurnState(state *discoveryFlowState) {
	stateMu.Lock()
	defer stateMu.Unlock()

	sessionState.LastAssistantTurnAt = nowRFC3339()
	conversationHistory = append(conversationHistory, ChatMessage{Role: "assistant", Content: state.BotMessage})
	if len(conversationHistory) > 16 {
		conversationHistory = cloneHistory(conversationHistory[len(conversationHistory)-16:])
	}

	response := ChatResponse{
		BotMessage:      state.BotMessage,
		Schema:          activeSchema,
		Extraction:      cloneExtraction(currentExtraction),
		IsComplete:      state.Ready,
		CurrentFieldKey: "",
		ActiveModes:     append([]string(nil), state.ActiveModes...),
		OutputCard:      state.OutputCard,
		CompletedFields: append([]string(nil), sessionState.CompletedFields...),
		MissingUnknowns: append([]string(nil), state.Missing...),
		ReadinessReason: state.ReadinessReason,
		Session:         sessionState,
		FieldStates:     cloneFieldStates(fieldStates),
		Trace:           state.Trace,
	}
	if state.NextField != nil {
		response.CurrentFieldKey = state.NextField.Key
	}
	state.Response = response
}
