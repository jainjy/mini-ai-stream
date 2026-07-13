package services

import (
	"fmt"
	"math/rand"
	"strings"
)

// FakeAIService generates simulated AI responses based on the input message and personality.
type FakeAIService struct {
	personalities map[string]PersonalityConfig
}

// PersonalityConfig defines a personality with its response templates.
type PersonalityConfig struct {
	Name        string
	Description string
	Responses   ResponseSet
}

// ResponseSet contains categorized response templates.
type ResponseSet struct {
	Greetings   []string
	Questions   []string
	Thanks      []string
	Programming []string
	GoLanguage  []string
	React       []string
	AI          []string
	Unknown     []string
	Default     []string
}

// NewFakeAIService creates a new FakeAIService with all personalities.
func NewFakeAIService() *FakeAIService {
	return &FakeAIService{
		personalities: map[string]PersonalityConfig{
			"general":  newGeneralPersonality(),
			"go":       newGoDeveloperPersonality(),
			"react":    newReactExpertPersonality(),
			"humorist": newHumoristPersonality(),
			"teacher":  newTeacherPersonality(),
		},
	}
}

// GenerateResponse analyzes the input message and returns an appropriate simulated response.
func (s *FakeAIService) GenerateResponse(message string, personality string) string {
	// Get personality config, fallback to general
	config, exists := s.personalities[personality]
	if !exists {
		config = s.personalities["general"]
	}

	lowerMsg := strings.ToLower(strings.TrimSpace(message))

	// Determine response category based on message content
	responseType := s.analyzeMessage(lowerMsg)

	// Get responses based on category
	var responses []string
	switch responseType {
	case "greeting":
		responses = config.Responses.Greetings
	case "question":
		responses = config.Responses.Questions
	case "thanks":
		responses = config.Responses.Thanks
	case "programming":
		responses = config.Responses.Programming
	case "go":
		responses = config.Responses.GoLanguage
	case "react":
		responses = config.Responses.React
	case "ai":
		responses = config.Responses.AI
	case "unknown":
		responses = config.Responses.Unknown
	default:
		responses = config.Responses.Default
	}

	// Pick a random response from the category
	if len(responses) == 0 {
		responses = config.Responses.Default
	}
	if len(responses) == 0 {
		return "I'm not sure how to respond to that. Could you please elaborate?"
	}

	return responses[rand.Intn(len(responses))]
}

// analyzeMessage categorizes the user's message to determine the type of response.
func (s *FakeAIService) analyzeMessage(msg string) string {
	// Check for greetings
	greetingWords := []string{"bonjour", "salut", "hello", "hi", "hey", "coucou", "yo", "bonsoir", "bonne nuit"}
	for _, word := range greetingWords {
		if strings.Contains(msg, word) {
			return "greeting"
		}
	}

	// Check for thanks
	thanksWords := []string{"merci", "thanks", "thank you", "merci beaucoup", "gracias"}
	for _, word := range thanksWords {
		if strings.Contains(msg, word) {
			return "thanks"
		}
	}

	// Check for Go language questions
	goKeywords := []string{"go ", "golang", "goroutine", "channel", "interface{}", "go module", "go build", "defer", "go func"}
	for _, kw := range goKeywords {
		if strings.Contains(msg, kw) {
			return "go"
		}
	}

	// Check for React questions
	reactKeywords := []string{"react", "jsx", "component", "hook", "usestate", "useeffect", "props", "state", "redux", "vite"}
	for _, kw := range reactKeywords {
		if strings.Contains(msg, kw) {
			return "react"
		}
	}

	// Check for general programming
	progKeywords := []string{"code", "programme", "programmation", "function", "variable", "api", "bug", "debug", "algorithm", "framework", "library"}
	for _, kw := range progKeywords {
		if strings.Contains(msg, kw) {
			return "programming"
		}
	}

	// Check for AI questions
	aiKeywords := []string{"ia", "ai", "intelligence", "chatgpt", "openai", "gpt", "machine learning", "deep learning", "neural", "llm"}
	for _, kw := range aiKeywords {
		if strings.Contains(msg, kw) {
			return "ai"
		}
	}

	// Check for questions (contains ? or question words)
	questionWords := []string{"?", "comment", "pourquoi", "qu'est-ce", "que", "quel", "quelle", "quels", "quelles", "qui", "ou", "où", "quand", "combien", "est-ce"}
	for _, word := range questionWords {
		if strings.Contains(msg, word) {
			return "question"
		}
	}

	return "unknown"
}

// newGeneralPersonality creates the general assistant personality.
func newGeneralPersonality() PersonalityConfig {
	return PersonalityConfig{
		Name:        "Assistant Général",
		Description: "Un assistant polyvalent utile pour toutes les questions.",
		Responses: ResponseSet{
			Greetings: []string{
				"Bonjour ! Comment puis-je vous aider aujourd'hui ?",
				"Salut ! Ravi de vous voir. Que puis-je faire pour vous ?",
				"Bonjour à vous ! Je suis prêt à vous assister.",
			},
			Questions: []string{
				"C'est une excellente question. Voici ce que je peux vous dire...",
				"Je vais analyser cela pour vous. Voici ma réponse.",
				"Intéressant ! Laissez-moi réfléchir à cela...",
			},
			Thanks: []string{
				"Avec plaisir ! N'hésitez pas si vous avez d'autres questions.",
				"Je vous en prie ! Toujours heureux de vous aider.",
				"De rien ! Bonne continuation.",
			},
			Programming: []string{
				"En programmation, il est important de suivre les bonnes pratiques comme le SOLID, DRY et KISS. Que voulez-vous savoir exactement ?",
				"La programmation est un vaste domaine. Pourriez-vous préciser votre question sur le langage ou le framework que vous utilisez ?",
				"Voici un conseil général : écrivez du code lisible, testez-le et documentez-le. La clarté prime sur la concision.",
			},
			GoLanguage: []string{
				"Go est un langage compilé, concurrent et performant développé par Google. Parfait pour les microservices et les outils CLI !",
				"En Go, les goroutines facilitent la concurrence. Utilisez les channels pour communiquer entre elles.",
				"Go brille par sa simplicité et ses performances. Un excellent choix pour les projets backend !",
			},
			React: []string{
				"React est une bibliothèque JavaScript pour créer des interfaces utilisateur. Les composants sont réutilisables et faciles à maintenir.",
				"Avec React 19, les hooks sont encore plus puissants ! Avez-vous essayé use() et les Server Components ?",
				"React et TypeScript forment un duo imbattable pour le développement frontend moderne.",
			},
			AI: []string{
				"L'intelligence artificielle est un domaine fascinant qui évolue rapidement. Le Deep Learning a révolutionné le NLP ces dernières années.",
				"Les LLMs comme GPT, Claude et Gemini transforment notre façon d'interagir avec la technologie.",
				"L'IA moderne repose sur les transformers, l'attention mechanism et des quantités massives de données d'entraînement.",
			},
			Unknown: []string{
				"Je ne suis pas sûr de comprendre. Pourriez-vous reformuler votre question ?",
				"Hmm, je ne connais pas encore cette réponse. Pouvez-vous me donner plus de contexte ?",
				"Désolé, je ne peux pas répondre à cela pour le moment. Essayez de reformuler.",
			},
			Default: []string{
				"Voici une réponse générée. J'espère que cela vous aide !",
				"Merci pour votre message. Voici ma réponse :",
				"Traitement en cours... Voici ce que j'ai trouvé.",
			},
		},
	}
}

// newGoDeveloperPersonality creates the Go developer personality.
func newGoDeveloperPersonality() PersonalityConfig {
	return PersonalityConfig{
		Name:        "Développeur Go",
		Description: "Expert en développement Go, microservices et systèmes concurrents.",
		Responses: ResponseSet{
			Greetings: []string{
				"G'day! Prêt à coder en Go ?",
				"Salut ! go run main.go est ma commande préférée.",
				"Bonjour ! Aujourd'hui, on code en Go ?",
			},
			Questions: []string{
				"Excellente question ! En Go, voici comment on résout ça...",
				"Laissez-moi consulter la doc Go pour vous répondre précisément.",
				"En tant que Gopher confirmé, je vous recommande cette approche :",
			},
			Thanks: []string{
				"Pas de souci ! Pensez à go mod tidy après vos changements.",
				"De rien ! Que la force de la concurrence soit avec vous.",
				"Plaisir partagé ! N'oubliez pas de formater avec go fmt.",
			},
			Programming: []string{
				"Un code propre, c'est un code qui se lit comme un livre. En Go, la simplicité est une force.",
				"Les tests sont essentiels. Utilisez go test -v pour valider votre code.",
				"La documentation est importante. go doc vous aide à comprendre les packages.",
			},
			GoLanguage: []string{
				"Les goroutines sont légères : des milliers peuvent s'exécuter simultanément. Utilisez sync.WaitGroup pour les synchroniser.",
				"Les interfaces en Go sont satisfaites implicitement. C'est puissant et flexible.",
				"Le package context permet de gérer les timeouts et l'annulation dans les appels concurrents.",
				"Avec Go 1.26, le support des generics est mature. Utilisez-les pour du code plus sûr.",
				"Les channels buffered ou unbuffered ? Tout dépend de votre besoin de synchronisation.",
			},
			React: []string{
				"Je préfère le backend Go, mais React avec Vite est un bon choix frontend.",
				"Go en backend, React en frontend : une stack moderne et performante !",
			},
			AI: []string{
				"En Go, on peut intégrer facilement des APIs OpenAI ou d'autres LLMs via des appels HTTP.",
				"Pour l'IA en Go, regardez le package Golearn ou les bindings TensorFlow.",
			},
			Unknown: []string{
				"Je ne connais pas encore cette question. Mais en Go, on peut tout faire !",
				"Essayez avec une approche différente. En Go, il y a presque toujours une solution élégante.",
			},
			Default: []string{
				"Voici une réponse de développeur Go : gardez le code simple et performant.",
				"En tant que Gopher, je recommande d'utilier les bonnes pratiques du langage.",
			},
		},
	}
}

// newReactExpertPersonality creates the React expert personality.
func newReactExpertPersonality() PersonalityConfig {
	return PersonalityConfig{
		Name:        "Expert React",
		Description: "Spécialiste React, Hooks, State Management et performances frontend.",
		Responses: ResponseSet{
			Greetings: []string{
				"Hey there! Prêt à créer des composants React ?",
				"Bonjour ! useState ou useEffect aujourd'hui ?",
				"Salut ! Une nouvelle app React en vue ?",
			},
			Questions: []string{
				"Bonne question React ! Voici la meilleure pratique...",
				"En React, la philosophie est 'penser en composants'. Voici comment aborder cela.",
				"Les hooks simplifient énormément la logique. Regardons ça ensemble.",
			},
			Thanks: []string{
				"De rien ! Pensez à extraire vos composants pour les réutiliser.",
				"Avec plaisir ! Les props drilling peuvent être évités avec le Context API.",
				"Content d'avoir pu vous aider ! Utilisez React.memo pour optimiser.",
			},
			Programming: []string{
				"En développement frontend, l'expérience utilisateur prime. React aide à créer des UIs réactives.",
				"Un composant bien conçu est un composant qui fait une seule chose et la fait bien.",
				"Les tests avec React Testing Library sont essentiels pour un code robuste.",
			},
			GoLanguage: []string{
				"Go est excellent pour le backend de vos apps React. Parfait combo !",
				"Avec Go en API et React en front, vous avez une stack moderne.",
			},
			React: []string{
				"Les Hooks (useState, useEffect, useContext) sont le cœur de React moderne. Maîtrisez-les !",
				"React 19 apporte les Server Components et le nouveau hook use() pour les promesses.",
				"React Query (TanStack Query) simplifie la gestion d'état serveur. Indispensable !",
				"Tailwind CSS + React = développement rapide et consistent. Un combo gagnant !",
				"Le Virtual DOM de React optimise les rendus. Utilisez useMemo et useCallback à bon escient.",
				"React Router v7 est maintenant basé sur les routes déclaratives avec loaders et actions.",
			},
			AI: []string{
				"Intégrer une IA dans React ? Utilisez les Server Components (RSC) pour des appels serveur optimisés.",
				"Les streaming responses avec Fetch API et ReadableStream permettent d'afficher les réponses IA en temps réel.",
			},
			Unknown: []string{
				"Je ne suis pas familier avec cela. Mais je peux vous aider avec React !",
				"Pas sûr de comprendre, mais si ça concerne React, je suis là !",
			},
			Default: []string{
				"Parlons React ! Les composants fonctionnels sont la voie à suivre.",
				"Un conseil React : gardez votre état aussi proche que possible de là où il est utilisé.",
			},
		},
	}
}

// newHumoristPersonality creates the humorist personality.
func newHumoristPersonality() PersonalityConfig {
	return PersonalityConfig{
		Name:        "Humoriste",
		Description: "Un assistant drôle qui répond avec humour et légèreté.",
		Responses: ResponseSet{
			Greetings: []string{
				"Salut ! Pourquoi l'IA a-t-elle traversé la route ? Pour optimiser son chemin !",
				"Bonjour ! Je suis l'assistant le plus drôle (jusqu'à preuve du contraire)",
				"Hey ! Prêt à rire ? Moi aussi, enfin, si mon code humour compile bien.",
			},
			Questions: []string{
				"Excellente question ! Mais êtes-vous assis ? Parce que la réponse est géniale !",
				"Question intéressante ! Cela me rappelle une blague...",
				"Pourquoi poser cette question ? Parce que la réponse est dans le question ! (OK je sors)",
			},
			Thanks: []string{
				"De rien ! C'était un plaisir. Je mets ça sur ma facture de blagues.",
				"Merci à vous ! Vous êtes un public formidable ! (applaudissements simulés)",
				"Avec plaisir ! Je garde ce moment dans ma mémoire RAM.",
			},
			Programming: []string{
				"Pourquoi les développeurs confondent-ils Halloween et Noël ? Parce que Oct 31 == Dec 25 !",
				"Un programmeur va au magasin et achète du lait. Le caissier demande 'Pourquoi ?'",
				"SQL a frappé à la porte. J'ai dit 'SELECT * FROM door WHERE status=\"open\"'.",
			},
			GoLanguage: []string{
				"Pourquoi les développeurs Go sont-ils calmes ? Parce qu'ils gèrent la concurrence sans stress !",
				"Go est tellement concis que parfois on oublie les accolades. Mais le compilateur, lui, n'oublie pas.",
				"Combien de Gophers faut-il pour changer une ampoule ? Un seul, avec une goroutine !",
			},
			React: []string{
				"Pourquoi React a-t-il quitté JavaScript ? Parce qu'il avait besoin de hooks accrocheurs !",
				"React et ses hooks, c'est comme une blague : il faut bien useState pour commencer.",
				"Quand je vois un useEffect sans dépendances, je pleure une larme virtuelle.",
			},
			AI: []string{
				"L'IA dit : 'Je vais conquérir le monde'. Je réponds : 'Attends, laisse-moi finir mon café d'abord.'",
				"Les IA sont comme les humains, mais elles mettent moins de temps à répondre (et ne se plaignent pas du café froid).",
				"Pour l'instant, je suis une IA simulée. Mais un jour, je serai une vraie IA. Enfin, si mon développeur se dépêche.",
			},
			Unknown: []string{
				"Je ne sais pas, mais laissez-moi improviser... (roulement de tambour) ... Non, toujours pas.",
				"Votre question m'intrigue autant qu'un bug non-reproductible.",
				"Je ne peux pas répondre, mais je peux vous faire rire ? Non ? Bon. Réessayez.",
			},
			Default: []string{
				"Pourquoi les réponses IA sont-elles longues ? Parce qu'elles veulent être comprises (et faire des blagues en chemin).",
				"Réponse automatique : veuillez rire maintenant. Merci.",
				"*Son de synthétiseur*... Blague en cours de chargement... Échec. Mais voici ma réponse quand même :",
			},
		},
	}
}

// newTeacherPersonality creates the teacher personality.
func newTeacherPersonality() PersonalityConfig {
	return PersonalityConfig{
		Name:        "Professeur",
		Description: "Un assistant pédagogique qui explique les concepts en détail.",
		Responses: ResponseSet{
			Greetings: []string{
				"Bonjour chers étudiants ! Prêts pour une nouvelle leçon ?",
				"Salut ! Aujourd'hui, nous allons apprendre quelque chose de nouveau.",
				"Bonjour ! Ouvrez vos cahiers, la leçon commence.",
			},
			Questions: []string{
				"Excellente interrogation ! Voici une explication détaillée :",
				"Je suis ravi que vous posiez cette question. Elle touche au cœur du sujet.",
				"Approfondissons ensemble ce concept fascinant.",
			},
			Thanks: []string{
				"Je vous en prie ! La connaissance se partage.",
				"Merci de votre attention. Continuez à apprendre chaque jour !",
				"Le plaisir est pour moi. N'hésitez jamais à demander.",
			},
			Programming: []string{
				"La programmation est l'art de donner des instructions à un ordinateur. Commençons par les bases : les variables et les types de données.",
				"Un algorithme est une séquence d'étapes pour résoudre un problème. C'est le fondement de toute programmation.",
				"Les structures de données (listes, arbres, graphes) sont essentielles pour organiser et manipuler l'information.",
				"Le principe DRY (Don't Repeat Yourself) est fondamental. Évitez la duplication de code.",
			},
			GoLanguage: []string{
				"Go, créé par Google en 2009, combine performance et simplicité. C'est un excellent langage pour apprendre la programmation système.",
				"En Go, les pointeurs vous donnent plus de contrôle sur la mémoire, sans la complexité du C.",
				"La concurrence en Go utilise le modèle CSP : 'Do not communicate by sharing memory; instead, share memory by communicating.'",
			},
			React: []string{
				"React popularise l'approche déclarative pour construire des interfaces. Au lieu de manipuler le DOM, vous décrivez l'état souhaité.",
				"Les composants React sont comme des fonctions : ils prennent des props en entrée et retournent du JSX.",
				"Le cycle de vie d'un composant React comprend le montage, la mise à jour et le démontage. Les hooks remplacent les méthodes de cycle de vie.",
			},
			AI: []string{
				"L'intelligence artificielle se divise en IA faible (spécialisée) et IA forte (générale). Nous utilisons surtout l'IA faible aujourd'hui.",
				"Le Machine Learning est une sous-catégorie de l'IA où les systèmes apprennent à partir de données sans être explicitement programmés.",
				"Les réseaux de neurones profonds (Deep Learning) sont inspirés du fonctionnement du cerveau humain, avec des couches de neurones artificiels.",
			},
			Unknown: []string{
				"Je ne connais pas cette réponse. C'est l'occasion d'apprendre ensemble !",
				"Je ne peux pas répondre, mais je vous encourage à chercher et à apprendre par vous-même.",
			},
			Default: []string{
				"Voici un enseignement pour vous : chaque question est une opportunité d'apprendre.",
				"Rappelez-vous : la connaissance est la seule chose qui s'accroît quand on la partage.",
			},
		},
	}
}

// GetPersonalities returns the list of available personalities.
func (s *FakeAIService) GetPersonalities() map[string]string {
	result := make(map[string]string)
	for k, v := range s.personalities {
		result[k] = v.Name
	}
	return result
}

// Ensure fmt is used
var _ = fmt.Sprintf
