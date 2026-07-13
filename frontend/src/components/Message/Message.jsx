import { useState } from "react";
import { FiCopy, FiCheck, FiUser, FiCpu } from "react-icons/fi";
import clsx from "clsx";
import { formatMessageTime, copyToClipboard } from "../../utils/helpers";
import TypingIndicator from "../TypingIndicator/TypingIndicator";

export default function Message({ message, isStreaming }) {
  const [copied, setCopied] = useState(false);
  const isUser = message.role === "user";
  const isEmptyAssistant = !isUser && !message.content && isStreaming;

  const handleCopy = async () => {
    const success = await copyToClipboard(message.content);
    if (success) {
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  return (
    <div
      className={clsx(
        "flex gap-3 px-4 py-3",
        isUser ? "justify-end" : "justify-start",
      )}
    >
      {/* Avatar (assistant only) */}
      {!isUser && (
        <div className="flex-shrink-0 w-8 h-8 rounded-full bg-blue-600 dark:bg-blue-500 flex items-center justify-center">
          <FiCpu className="w-4 h-4 text-white" />
        </div>
      )}

      <div className={clsx("max-w-[80%] md:max-w-[70%]", isUser && "order-1")}>
        {/* Message bubble */}
        <div
          className={clsx(
            "rounded-2xl px-4 py-2.5",
            isUser
              ? "bg-blue-600 text-white rounded-br-sm"
              : "bg-gray-100 dark:bg-gray-800 text-gray-900 dark:text-gray-100 rounded-bl-sm",
          )}
        >
          {isEmptyAssistant ? (
            <TypingIndicator />
          ) : (
            <div className="whitespace-pre-wrap text-sm leading-relaxed">
              {message.content}
            </div>
          )}
        </div>

        {/* Metadata row */}
        <div
          className={clsx(
            "flex items-center gap-2 mt-1",
            isUser ? "justify-end" : "justify-start",
          )}
        >
          <span className="text-xs text-gray-400 dark:text-gray-500">
            {formatMessageTime(message.created_at)}
          </span>

          {/* Copy button (assistant only) */}
          {!isUser && message.content && !isStreaming && (
            <button
              onClick={handleCopy}
              className="text-xs text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 transition-colors"
              title="Copier"
            >
              {copied ? (
                <FiCheck className="w-3.5 h-3.5 text-green-500" />
              ) : (
                <FiCopy className="w-3.5 h-3.5" />
              )}
            </button>
          )}
        </div>
      </div>

      {/* Avatar (user only) */}
      {isUser && (
        <div className="flex-shrink-0 w-8 h-8 rounded-full bg-gray-600 dark:bg-gray-500 flex items-center justify-center order-2">
          <FiUser className="w-4 h-4 text-white" />
        </div>
      )}
    </div>
  );
}
