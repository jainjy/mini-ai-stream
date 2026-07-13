import { useState, useRef, useEffect } from "react";
import { FiSend, FiSquare, FiRefreshCw } from "react-icons/fi";
import Button from "../Button/Button";

export default function ChatInput({
  onSend,
  onStop,
  isStreaming,
  onRegenerate,
  hasMessages,
}) {
  const [input, setInput] = useState("");
  const textareaRef = useRef(null);

  // Auto-resize textarea
  useEffect(() => {
    const textarea = textareaRef.current;
    if (textarea) {
      textarea.style.height = "auto";
      textarea.style.height = Math.min(textarea.scrollHeight, 200) + "px";
    }
  }, [input]);

  // Focus input on mount
  useEffect(() => {
    textareaRef.current?.focus();
  }, []);

  const handleSubmit = () => {
    const trimmed = input.trim();
    if (!trimmed || isStreaming) return;
    setInput("");
    onSend(trimmed);
  };

  const handleKeyDown = (e) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      handleSubmit();
    }
  };

  return (
    <div className="border-t border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-900 px-4 py-3">
      <div className="max-w-3xl mx-auto">
        <div className="flex items-end gap-2 bg-gray-100 dark:bg-gray-800 rounded-2xl px-4 py-2 focus-within:ring-2 focus-within:ring-blue-500 transition-shadow">
          <textarea
            ref={textareaRef}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Écrivez votre message..."
            rows={1}
            disabled={isStreaming}
            className="flex-1 bg-transparent outline-none resize-none text-sm text-gray-900 dark:text-gray-100 placeholder-gray-400 dark:placeholder-gray-500 disabled:opacity-50 max-h-[200px]"
          />

          <div className="flex items-center gap-1 pb-0.5">
            {/* Regenerate button (only when there are messages and not streaming) */}
            {hasMessages && !isStreaming && (
              <Button
                variant="ghost"
                size="sm"
                onClick={onRegenerate}
                title="Régénérer"
              >
                <FiRefreshCw className="w-4 h-4" />
              </Button>
            )}

            {/* Stop / Send button */}
            {isStreaming ? (
              <Button
                variant="danger"
                size="sm"
                onClick={onStop}
                title="Arrêter"
              >
                <FiSquare className="w-4 h-4" />
              </Button>
            ) : (
              <Button
                variant="primary"
                size="sm"
                onClick={handleSubmit}
                disabled={!input.trim()}
                title="Envoyer"
              >
                <FiSend className="w-4 h-4" />
              </Button>
            )}
          </div>
        </div>
        <p className="text-xs text-gray-400 dark:text-gray-600 text-center mt-2">
          Mini AI Stream · Réponses simulées · Appuyez sur Entrée pour envoyer
        </p>
      </div>
    </div>
  );
}
