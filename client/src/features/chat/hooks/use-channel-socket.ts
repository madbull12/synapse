import { useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";

import { useSocketStore } from "@/store/use-socket-store";
import { useAuthStore } from "@/features/auth/store/use-auth-store";

import type { MessageDTO } from "../api/chat-dto";
import { appendMessage } from "../queries/message-cache";
import { messageKeys } from "../queries/message-keys";

function isMessage(value: unknown): value is MessageDTO {
  if (!value || typeof value !== "object") return false;

  const message = value as Partial<MessageDTO>;

  return (
    typeof message.id === "string" &&
    typeof message.channel_id === "string" &&
    typeof message.user_id === "string" &&
    typeof message.content === "string" &&
    typeof message.created_at === "string" &&
    typeof message.updated_at === "string" &&
    (!message.user || typeof message.user.name === "string")
  );
}

export function useChannelSocket(channelId: string, ready: boolean) {
  const queryClient = useQueryClient();

  const connect = useSocketStore((state) => state.connect);

  useEffect(() => {
    if (!channelId || !ready) return;

    const disconnect = connect(
      channelId,

      (payload) => {
        if (!payload || typeof payload !== "object") return;

        if (!("event" in payload) || payload.event !== "new_message") {
          return;
        }

        if ("data" in payload && isMessage(payload.data)) {
          appendMessage(queryClient, channelId, payload.data);
        }
      },

      () => {
        void queryClient.invalidateQueries({
          queryKey: messageKeys.channel(channelId),
        });
      },
    );

    const unsubscribe = useAuthStore.subscribe((state, previous) => {
      if (previous.isAuthenticated && !state.isAuthenticated) {
        disconnect();
      }
    });

    return () => {
      unsubscribe();
      disconnect();
    };
  }, [channelId, ready, connect, queryClient]);
}
