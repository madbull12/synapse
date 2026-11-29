import { create } from "zustand";

interface SocketState {
  socket: WebSocket | null;
  isConnected: boolean;
  connect: (channelId: string, token: string) => void;
  disconnect: () => void;
  on: (event: string, callback: (data: any) => void) => () => void;
}

export const useSocketStore = create<SocketState>((set, get) => {
  let reconnectTimeout: NodeJS.Timeout | null = null;
  const eventListeners = new Map<string, Set<(data: any) => void>>();

  return {
    socket: null,
    isConnected: false,

    connect: (channelId: string, token: string) => {
      const currentSocket = get().socket;
      if (currentSocket) currentSocket.close();

      if (reconnectTimeout) clearTimeout(reconnectTimeout);

      const wsUrl = `ws://localhost:8080/api/v1/channels/${channelId}/ws?token=${token}`;
      const socket = new WebSocket(wsUrl);

      socket.onopen = () => {
        set({ socket, isConnected: true });
      };

      socket.onmessage = (event) => {
        try {
          const payload = JSON.parse(event.data);
          const listeners = eventListeners.get(payload.event);
          if (listeners) {
            listeners.forEach((callback) => callback(payload.data));
          }
        } catch (err) {
          console.error("Failed to parse WebSocket frame:", err);
        }
      };

      socket.onclose = () => {
        set({ socket: null, isConnected: false });
        reconnectTimeout = setTimeout(() => {
          get().connect(channelId, token);
        }, 3000);
      };

      socket.onerror = () => {
        socket.close();
      };
    },

    disconnect: () => {
      if (reconnectTimeout) clearTimeout(reconnectTimeout);
      const { socket } = get();
      if (socket) socket.close();
      set({ socket: null, isConnected: false });
    },

    on: (event: string, callback: (data: any) => void) => {
      if (!eventListeners.has(event)) {
        eventListeners.set(event, new Set());
      }
      eventListeners.get(event)?.add(callback);

      return () => {
        eventListeners.get(event)?.delete(callback);
      };
    },
  };
});
