import { useQuery } from "@tanstack/react-query";
import { chatService } from "../service";
import { ChannelMessagesResponse } from "../types/api";
import { AxiosError } from "axios";
import { APIError } from "@/types";

export const useChannelMessages = (channelId: string) => {
  return useQuery<ChannelMessagesResponse, AxiosError<APIError>>({
    queryKey: ["messages", channelId],
    queryFn: () => chatService.getChannelMessages(channelId),
    enabled: !!channelId,
  });
};
