import React from "react";

interface TerminalWindowProps {
  children: React.ReactNode;
}

export const TerminalWindow: React.FC<TerminalWindowProps> = ({ children }) => {
  return (
    <div
      style={{
        borderRadius: 16,
        overflow: "hidden",
        boxShadow: "0 8px 32px rgba(0, 0, 0, 0.3)",
        backgroundColor: "#1a1a1a",
        position: "relative",
      }}
    >
      {/* Title bar - macOS style */}
      <div
        style={{
          height: 44,
          backgroundColor: "#2a2a2a",
          borderBottom: "1px solid #3a3a3a",
          display: "flex",
          alignItems: "center",
          padding: "0 16px",
          position: "relative",
        }}
      >
        {/* Traffic lights */}
        <div style={{ display: "flex", gap: 8, zIndex: 1 }}>
          <TrafficLight color="#ff5f56" />
          <TrafficLight color="#ffbd2e" />
          <TrafficLight color="#27c93f" />
        </div>

        {/* Title */}
        <div
          style={{
            position: "absolute",
            left: "50%",
            transform: "translateX(-50%)",
            color: "rgba(255, 255, 255, 0.5)",
            fontSize: 12,
            fontWeight: 500,
            letterSpacing: "0.03em",
            fontFamily: '"SF Mono", Monaco, "Courier New", monospace',
          }}
        >
          yt-api — Terminal
        </div>
      </div>

      {/* Terminal content */}
      <div
        style={{
          padding: "24px 32px",
          fontSize: 20,
          lineHeight: 1.7,
          color: "#e8e8e8",
          minHeight: 320,
          fontFamily: '"SF Mono", Monaco, "Courier New", monospace',
          position: "relative",
        }}
      >
        {children}
      </div>
    </div>
  );
};

interface TrafficLightProps {
  color: string;
}

const TrafficLight: React.FC<TrafficLightProps> = ({ color }) => (
  <div
    style={{
      width: 12,
      height: 12,
      borderRadius: "50%",
      backgroundColor: color,
    }}
  />
);
