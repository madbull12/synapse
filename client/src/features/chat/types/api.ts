import { APIResponse } from "@/types";

export interface MessageDTO {
  id: string;
  channel_id?: string;
  user_id: string;
  content: string;
  created_at: string;
  updated_at: string;
}

export interface ChannelMessagesDTO {
  messages: MessageDTO[];
  next_cursor: string | null;
  has_more: boolean;
}

export type ChannelMessagesResponse = APIResponse<ChannelMessagesDTO>;
