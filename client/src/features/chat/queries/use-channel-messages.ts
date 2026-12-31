import { useQuery } from "@tanstack/react-query";
import { chatService } from "../api/chat-api";
import type { ChannelMessagesResponse } from "../api/chat-dto";
import { messageKeys } from "./message-keys";
import type { AxiosError } from "axios";
import type { APIError } from "@/types";

export const useChannelMessages = (channelId: string) => {
  return useQuery<ChannelMessagesResponse, AxiosError<APIError>>({
    queryKey: messageKeys.channel(channelId),
    queryFn: () => chatService.getChannelMessages(channelId),
    enabled: !!channelId,
  });
};
