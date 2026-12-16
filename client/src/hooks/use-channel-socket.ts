import { useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useSocketStore } from "@/store/use-socket-store";

export function useChannelSocket(channelId: string, token: string) {
  const queryClient = useQueryClient();
  const { connect, disconnect, isConnected, on } = useSocketStore();

  useEffect(() => {
    if (!channelId || !token) return;

    connect(channelId, token);

    const unsubscribe = on("new_message", (newMessage) => {
      queryClient.setQueryData(
        ["messages", channelId],
        (oldMessages: any[] | undefined) => {
          if (!oldMessages) return [newMessage];
          if (oldMessages.some((m) => m.id === newMessage.id))
            return oldMessages;
          return [...oldMessages, newMessage];
        },
      );
    });

    return () => {
      unsubscribe();
      disconnect();
    };
  }, [channelId, token, connect, disconnect, on, queryClient]);

  return { isConnected };
}
