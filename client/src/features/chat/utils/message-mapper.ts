import type { MessageDTO } from "../api/chat-dto";
import type { Message } from "../types/message";

export function mapMessage(message: MessageDTO): Message {
  const sender = message.user?.name.trim() || "Unknown";

  const avatar = sender
    .split(/\s+/)
    .slice(0, 2)
    .map((word) => word[0])
    .join("")
    .toUpperCase();

  return {
    id: message.id,
    sender,
    avatar,
    content: message.content,
    time: new Date(message.created_at).toLocaleTimeString([], {
      hour: "2-digit",
      minute: "2-digit",
    }),
    isAI: false,
  };
}
