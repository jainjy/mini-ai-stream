import { createContext, useContext, useReducer, useCallback } from "react";
import streamService from "../services/streamService";
import { generateId } from "../utils/helpers";

// Action types
const ACTIONS = {
  SET_LOADING: "SET_LOADING",
  SET_STREAMING: "SET_STREAMING",
  ADD_MESSAGE: "ADD_MESSAGE",
  UPDATE_LAST_MESSAGE: "UPDATE_LAST_MESSAGE",
  SET_CONVERSATION_ID: "SET_CONVERSATION_ID",
  SET_CONVERSATIONS: "SET_CONVERSATIONS",
  ADD_CONVERSATION: "ADD_CONVERSATION",
  REMOVE_CONVERSATION: "REMOVE_CONVERSATION",
  SET_ERROR: "SET_ERROR",
  CLEAR_MESSAGES: "CLEAR_MESSAGES",
  SET_PERSONALITY: "SET_PERSONALITY",
};

const initialState = {
  messages: [],
  conversations: [],
  currentConversationId: null,
  isStreaming: false,
  isLoading: false,
  error: null,
  personality: "general",
};

function chatReducer(state, action) {
  switch (action.type) {
    case ACTIONS.SET_LOADING:
      return { ...state, isLoading: action.payload };

    case ACTIONS.SET_STREAMING:
      return { ...state, isStreaming: action.payload };

    case ACTIONS.ADD_MESSAGE:
      return {
        ...state,
        messages: [...state.messages, action.payload],
      };

    case ACTIONS.UPDATE_LAST_MESSAGE: {
      if (state.messages.length === 0) return state;
      const updatedMessages = [...state.messages];
      const lastIndex = updatedMessages.length - 1;
      updatedMessages[lastIndex] = {
        ...updatedMessages[lastIndex],
        content: updatedMessages[lastIndex].content + (action.payload || ""),
      };
      return { ...state, messages: updatedMessages };
    }

    case ACTIONS.SET_CONVERSATION_ID:
      return { ...state, currentConversationId: action.payload };

    case ACTIONS.SET_CONVERSATIONS:
      return { ...state, conversations: action.payload };

    case ACTIONS.ADD_CONVERSATION:
      return {
        ...state,
        conversations: [action.payload, ...state.conversations],
      };

    case ACTIONS.REMOVE_CONVERSATION:
      return {
        ...state,
        conversations: state.conversations.filter(
          (c) => c.id !== action.payload,
        ),
        messages:
          state.currentConversationId === action.payload ? [] : state.messages,
        currentConversationId:
          state.currentConversationId === action.payload
            ? null
            : state.currentConversationId,
      };

    case ACTIONS.SET_ERROR:
      return { ...state, error: action.payload };

    case ACTIONS.CLEAR_MESSAGES:
      return {
        ...state,
        messages: [],
        currentConversationId: null,
        error: null,
      };

    case ACTIONS.SET_PERSONALITY:
      return { ...state, personality: action.payload };

    default:
      return state;
  }
}

const ChatContext = createContext(null);

export function ChatProvider({ children }) {
  const [state, dispatch] = useReducer(chatReducer, initialState);

  const sendMessage = useCallback(
    async (message) => {
      if (!message.trim() || state.isStreaming) return;

      // Add user message
      const userMessage = {
        id: generateId(),
        role: "user",
        content: message,
        created_at: new Date().toISOString(),
      };
      dispatch({ type: ACTIONS.ADD_MESSAGE, payload: userMessage });

      // Add placeholder assistant message
      const assistantMessage = {
        id: generateId(),
        role: "assistant",
        content: "",
        created_at: new Date().toISOString(),
      };
      dispatch({ type: ACTIONS.ADD_MESSAGE, payload: assistantMessage });
      dispatch({ type: ACTIONS.SET_STREAMING, payload: true });
      dispatch({ type: ACTIONS.SET_ERROR, payload: null });

      try {
        await streamService.startStream(
          {
            message,
            conversation_id: state.currentConversationId,
            personality: state.personality,
          },
          {
            onChunk: (chunk) => {
              if (chunk.content) {
                dispatch({
                  type: ACTIONS.UPDATE_LAST_MESSAGE,
                  payload: chunk.content,
                });
              }
              if (chunk.conversation_id) {
                dispatch({
                  type: ACTIONS.SET_CONVERSATION_ID,
                  payload: chunk.conversation_id,
                });
              }
            },
            onDone: () => {
              dispatch({ type: ACTIONS.SET_STREAMING, payload: false });
            },
            onError: (error) => {
              dispatch({ type: ACTIONS.SET_STREAMING, payload: false });
              dispatch({ type: ACTIONS.SET_ERROR, payload: error });
            },
          },
        );
      } catch (error) {
        dispatch({ type: ACTIONS.SET_STREAMING, payload: false });
        dispatch({ type: ACTIONS.SET_ERROR, payload: error.message });
      }
    },
    [state.isStreaming, state.currentConversationId, state.personality],
  );

  const stopStreaming = useCallback(() => {
    streamService.stopStream();
    dispatch({ type: ACTIONS.SET_STREAMING, payload: false });
  }, []);

  const clearConversation = useCallback(() => {
    dispatch({ type: ACTIONS.CLEAR_MESSAGES });
  }, []);

  const setPersonality = useCallback((personality) => {
    dispatch({ type: ACTIONS.SET_PERSONALITY, payload: personality });
  }, []);

  const value = {
    messages: state.messages,
    conversations: state.conversations,
    currentConversationId: state.currentConversationId,
    isStreaming: state.isStreaming,
    isLoading: state.isLoading,
    error: state.error,
    personality: state.personality,
    sendMessage,
    stopStreaming,
    clearConversation,
    setPersonality,
    dispatch,
  };

  return <ChatContext.Provider value={value}>{children}</ChatContext.Provider>;
}

export function useChat() {
  const context = useContext(ChatContext);
  if (!context) {
    throw new Error("useChat must be used within a ChatProvider");
  }
  return context;
}
