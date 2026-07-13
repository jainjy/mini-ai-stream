import { useEffect, useRef } from "react";
import { FiMessageSquare } from "react-icons/fi";
import Message from "../Message/Message";

export default function Conversation({ messages, isStreaming }) {
  const bottomRef = useRef(null);

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  if (messages.length === 0) {
    return (
      <div className="flex-1 flex items-center justify-center">
        <div className="text-center px-4">
          <div className="w-16 h-16 mx-auto mb-4 rounded-full bg-blue-100 dark:bg-blue-900/30 flex items-center justify-center">
            <FiMessageSquare className="w-8 h-8 text-blue-600 dark:text-blue-400" />
          </div>
          <h2 className="text-xl font-semibold text-gray-700 dark:text-gray-300 mb-2">
            Mini AI Stream
          </h2>
          <p className="text-gray-500 dark:text-gray-400 max-w-md">
            Posez une question ou discutez avec l'assistant. Les réponses sont
            simulées et apparaîtront progressivement.
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="flex-1 overflow-y-auto py-4">
      {messages.map((msg) => (
        <Message key={msg.id} message={msg} isStreaming={isStreaming} />
      ))}
      <div ref={bottomRef} />
    </div>
  );
}
