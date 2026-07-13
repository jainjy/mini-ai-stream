import { useState } from "react";
import {
  FiPlus,
  FiTrash2,
  FiMessageSquare,
  FiChevronLeft,
  FiChevronRight,
} from "react-icons/fi";
import clsx from "clsx";
import { formatRelativeTime } from "../../utils/helpers";
import Button from "../Button/Button";

export default function Sidebar({
  conversations,
  currentConversationId,
  onSelectConversation,
  onNewConversation,
  onDeleteConversation,
}) {
  const [isOpen, setIsOpen] = useState(true);

  const toggleSidebar = () => setIsOpen(!isOpen);

  return (
    <>
      {/* Mobile overlay */}
      {isOpen && (
        <div
          className="fixed inset-0 bg-black/50 z-20 lg:hidden"
          onClick={() => setIsOpen(false)}
        />
      )}

      <aside
        className={clsx(
          "fixed lg:relative z-30 h-full bg-gray-50 dark:bg-gray-950 border-r border-gray-200 dark:border-gray-800 transition-all duration-300 flex flex-col",
          isOpen ? "w-72" : "w-0 lg:w-16 overflow-hidden",
        )}
      >
        {/* Header */}
        <div className="flex items-center justify-between p-3 border-b border-gray-200 dark:border-gray-800">
          {isOpen && (
            <h2 className="text-sm font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">
              Conversations
            </h2>
          )}
          <div className="flex items-center gap-1">
            <Button
              variant="ghost"
              size="sm"
              onClick={onNewConversation}
              title="Nouvelle conversation"
            >
              <FiPlus className="w-4 h-4" />
            </Button>
            <Button
              variant="ghost"
              size="sm"
              onClick={toggleSidebar}
              title={isOpen ? "Fermer" : "Ouvrir"}
            >
              {isOpen ? (
                <FiChevronLeft className="w-4 h-4" />
              ) : (
                <FiChevronRight className="w-4 h-4" />
              )}
            </Button>
          </div>
        </div>

        {/* Conversation list */}
        <div className="flex-1 overflow-y-auto p-2 space-y-1">
          {conversations.length === 0 ? (
            <div className="text-center py-8 text-gray-400 dark:text-gray-600 text-sm">
              {isOpen && "Aucune conversation"}
            </div>
          ) : (
            conversations.map((conv) => (
              <div
                key={conv.id}
                className={clsx(
                  "group flex items-center gap-2 px-3 py-2 rounded-lg cursor-pointer transition-colors",
                  conv.id === currentConversationId
                    ? "bg-blue-100 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300"
                    : "hover:bg-gray-200 dark:hover:bg-gray-800 text-gray-700 dark:text-gray-300",
                )}
                onClick={() => onSelectConversation(conv.id)}
              >
                <FiMessageSquare className="w-4 h-4 shrink-0" />
                {isOpen && (
                  <>
                    <div className="flex-1 min-w-0">
                      <p className="text-sm truncate">
                        {conv.title || "Nouvelle conversation"}
                      </p>
                      <p className="text-xs text-gray-400 dark:text-gray-500">
                        {formatRelativeTime(conv.created_at)}
                      </p>
                    </div>
                    <button
                      onClick={(e) => {
                        e.stopPropagation();
                        onDeleteConversation(conv.id);
                      }}
                      className="opacity-0 group-hover:opacity-100 p-1 hover:bg-red-100 dark:hover:bg-red-900/30 rounded transition-all"
                      title="Supprimer"
                    >
                      <FiTrash2 className="w-3.5 h-3.5 text-red-500" />
                    </button>
                  </>
                )}
              </div>
            ))
          )}
        </div>
      </aside>
    </>
  );
}
