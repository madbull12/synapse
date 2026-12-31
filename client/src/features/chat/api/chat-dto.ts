import type { APIResponse } from "@/types";

export interface MessageDTO {
  id: string;
  channel_id?: string;
  user_id: string;
  content: string;
  created_at: string;
  updated_at: string;
  user?: {
    id: string;
    name: string;
    email: string;
  };
}

export interface ChannelMessagesDTO {
  messages: MessageDTO[];
  next_cursor: string | null;
  has_more: boolean;
}

export type ChannelMessagesResponse = APIResponse<ChannelMessagesDTO>;

export interface SendMessageDTO {
  content: string;
}

export type SendMessageResponse = APIResponse<MessageDTO>;
