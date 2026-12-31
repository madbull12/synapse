import { create } from "zustand";

interface SocketState {
  isConnected: boolean;

  connect: (
    channelId: string,
    onMessage: (payload: unknown) => void,
    onOpen: () => void,
  ) => () => void;
}

export const useSocketStore = create<SocketState>((set) => {
  let disconnect: (() => void) | undefined;

  return {
    isConnected: false,

    connect(channelId, onMessage, onOpen) {
      disconnect?.();

      const url = new URL(
        process.env.NEXT_PUBLIC_API_URL || "/api/v1",
        window.location.origin,
      );

      url.protocol = url.protocol === "https:" ? "wss:" : "ws:";

      url.pathname = `${url.pathname.replace(/\/$/, "")}/channels/${encodeURIComponent(channelId)}/ws`;

      let active = true;
      let socket: WebSocket;
      let reconnectTimeout: ReturnType<typeof setTimeout> | undefined;
      let retryDelay = 1000;

      function open() {
        if (!active) return;

        const ws = new WebSocket(url);
        socket = ws;

        ws.onopen = () => {
          if (!active || socket !== ws) return;

          retryDelay = 1000;
          set({ isConnected: true });

          onOpen();
        };

        ws.onmessage = ({ data }) => {
          if (!active || socket !== ws) return;
          if (typeof data !== "string") return;

          for (const line of data.split("\n")) {
            let payload: unknown;

            try {
              payload = JSON.parse(line);
            } catch {
              continue;
            }

            onMessage(payload);
          }
        };

        ws.onclose = () => {
          if (!active || socket !== ws) return;

          set({ isConnected: false });

          reconnectTimeout = setTimeout(open, retryDelay);

          retryDelay = Math.min(retryDelay * 2, 30000);
        };
      }

      disconnect = () => {
        if (!active) return;

        active = false;

        clearTimeout(reconnectTimeout);
        socket.close();

        set({ isConnected: false });
      };

      open();

      return disconnect;
    },
  };
});
