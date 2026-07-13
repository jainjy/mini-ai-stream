import { useEffect } from "react";
import { useChat } from "../contexts/ChatContext";
import {
  createConversation,
  listConversations,
  deleteConversation,
  getConversation,
} from "../api/chatApi";
import MainLayout from "../layouts/MainLayout";
import Sidebar from "../components/Sidebar/Sidebar";
import Conversation from "../components/Conversation/Conversation";
import ChatInput from "../components/ChatInput/ChatInput";
import toast from "react-hot-toast";

export default function ChatPage() {
  const {
    messages,
    conversations,
    currentConversationId,
    isStreaming,
    sendMessage,
    stopStreaming,
    dispatch,
  } = useChat();

  const loadConversations = async () => {
    try {
      const convs = await listConversations();
      dispatch({ type: "SET_CONVERSATIONS", payload: convs });
    } catch {
      // Silently fail - conversations list is not critical
    }
  };

  // Load conversations on mount
  useEffect(() => {
    loadConversations();
  }, []);

  const handleNewConversation = async () => {
    try {
      const conv = await createConversation();
      dispatch({ type: "ADD_CONVERSATION", payload: conv });
      dispatch({ type: "SET_CONVERSATION_ID", payload: conv.id });
      dispatch({ type: "CLEAR_MESSAGES" });
    } catch (error) {
      toast.error("Impossible de créer une conversation");
    }
  };

  const handleSelectConversation = async (id) => {
    try {
      const conv = await getConversation(id);
      dispatch({ type: "SET_CONVERSATION_ID", payload: id });
      dispatch({ type: "CLEAR_MESSAGES" });
      // Load messages from the conversation
      for (const msg of conv.messages) {
        dispatch({ type: "ADD_MESSAGE", payload: msg });
      }
    } catch (error) {
      toast.error("Impossible de charger la conversation");
    }
  };

  const handleDeleteConversation = async (id) => {
    try {
      await deleteConversation(id);
      dispatch({ type: "REMOVE_CONVERSATION", payload: id });
      toast.success("Conversation supprimée");
    } catch (error) {
      toast.error("Impossible de supprimer la conversation");
    }
  };

  const handleRegenerate = () => {
    // Regenerate the last assistant message
    if (messages.length >= 2) {
      const lastUserMessage = [...messages]
        .reverse()
        .find((m) => m.role === "user");
      if (lastUserMessage) {
        // Remove last assistant message if exists
        const msgs = [...messages];
        if (msgs[msgs.length - 1].role === "assistant") {
          msgs.pop();
        }
        dispatch({ type: "CLEAR_MESSAGES" });
        msgs.forEach((msg) => dispatch({ type: "ADD_MESSAGE", payload: msg }));
        sendMessage(lastUserMessage.content);
      }
    }
  };

  return (
    <MainLayout>
      <Sidebar
        conversations={conversations}
        currentConversationId={currentConversationId}
        onSelectConversation={handleSelectConversation}
        onNewConversation={handleNewConversation}
        onDeleteConversation={handleDeleteConversation}
      />
      <div className="flex-1 flex flex-col">
        <Conversation messages={messages} isStreaming={isStreaming} />
        <ChatInput
          onSend={sendMessage}
          onStop={stopStreaming}
          isStreaming={isStreaming}
          onRegenerate={handleRegenerate}
          hasMessages={messages.length > 0}
        />
      </div>
    </MainLayout>
  );
}
