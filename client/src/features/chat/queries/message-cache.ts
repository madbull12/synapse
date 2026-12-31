import type { QueryClient } from "@tanstack/react-query";
import type { ChannelMessagesResponse, MessageDTO } from "../api/chat-dto";
import { messageKeys } from "./message-keys";

export function appendMessage(
  queryClient: QueryClient,
  channelId: string,
  message: MessageDTO,
) {
  if (message.channel_id !== channelId) return;

  const queryKey = messageKeys.channel(channelId);
  queryClient.setQueryData<ChannelMessagesResponse>(queryKey, (page) => {
    if (!page) return;
    const { messages } = page.data;
    if (messages.some(({ id }) => id === message.id)) return;

    return {
      ...page,
      data: { ...page.data, messages: [...messages, message] },
    };
  });
}
