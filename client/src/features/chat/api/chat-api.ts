import { privateApi } from "@/lib/api";
import type {
  ChannelMessagesResponse,
  SendMessageDTO,
  SendMessageResponse,
} from "./chat-dto";

export const chatService = {
  async getChannelMessages(
    channelId: string,
  ): Promise<ChannelMessagesResponse> {
    const res = await privateApi.get<ChannelMessagesResponse>(
      `/channels/${channelId}/messages`,
    );
    return res.data;
  },

  async sendMessage(
    channelId: string,
    data: SendMessageDTO,
  ): Promise<SendMessageResponse> {
    const res = await privateApi.post<SendMessageResponse>(
      `/channels/${channelId}/messages`,
      data,
    );

    return res.data;
  },
};
