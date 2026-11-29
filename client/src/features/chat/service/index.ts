import { privateApi } from "@/lib/api";
import { ChannelMessagesResponse } from "@/features/chat/types/api";

export const chatService = {
  async getChannelMessages(
    channelId: string,
  ): Promise<ChannelMessagesResponse> {
    const res = await privateApi.get<ChannelMessagesResponse>(
      `/channels/${channelId}/messages`,
    );
    return res.data;
  },
};
