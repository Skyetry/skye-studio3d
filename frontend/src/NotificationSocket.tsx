import { useEffect, useState } from "react";

type NotificationMessage = {
  type: string;
  message: string;
  orderId: number;
  orderType: "order" | "custom_order";
  status: string;
};

export function NotificationSocket() {
  const [notification, setNotification] = useState<NotificationMessage | null>(null);

  useEffect(() => {
    const socket = new WebSocket("ws://localhost:8083/ws");

    socket.onopen = () => {
      console.log("WebSocket connected");
    };

    socket.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data) as NotificationMessage;
        setNotification(data);

        setTimeout(() => {
          setNotification(null);
        }, 5000);
      } catch (error) {
        console.error("Invalid WebSocket message", error);
      }
    };

    socket.onerror = (error) => {
      console.error("WebSocket error", error);
    };

    socket.onclose = () => {
      console.log("WebSocket disconnected");
    };

    return () => {
      socket.close();
    };
  }, []);

  if (!notification) {
    return null;
  }

  return (
    <div
      style={{
        position: "fixed",
        right: "20px",
        bottom: "20px",
        zIndex: 9999,
        background: "#111827",
        color: "white",
        padding: "16px 20px",
        borderRadius: "12px",
        boxShadow: "0 10px 25px rgba(0,0,0,0.25)",
        maxWidth: "360px",
      }}
    >
      <strong>{notification.message}</strong>

      <div style={{ marginTop: "6px", fontSize: "14px" }}>
        {notification.orderType === "order"
          ? "Заказ"
          : "Индивидуальный заказ"}{" "}
        #{notification.orderId}
      </div>

      <div style={{ marginTop: "4px", fontSize: "14px" }}>
        Новый статус: <b>{notification.status}</b>
      </div>
    </div>
  );
}