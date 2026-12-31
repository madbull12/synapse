import { useMutation, useQueryClient } from "@tanstack/react-query";
import { chatService } from "../api/chat-api";
import type { SendMessageDTO } from "../api/chat-dto";
import { appendMessage } from "./message-cache";

export function useSendMessage(channelId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: SendMessageDTO) =>
      chatService.sendMessage(channelId, data),
    onSuccess: ({ data }) => {
      if (data.channel_id) appendMessage(queryClient, data.channel_id, data);
    },
  });
}
