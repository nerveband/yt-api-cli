import React from "react";
import {
  AbsoluteFill,
  useCurrentFrame,
  useVideoConfig,
  interpolate,
  spring,
} from "remotion";
import { TerminalWindow } from "./components/TerminalWindow";
import { TypewriterText } from "./components/TypewriterText";
import { OutputDisplay } from "./components/OutputDisplay";

// Color palette - keeping YouTube red theme
const COLORS = {
  background: "#1a0000",
  gradientStart: "#FF0000",
  gradientEnd: "#8B0000",
  command: "#4FC3F7",
  accent1: "#FF0000",
  accent2: "#FFD600",
  text: "#ffffff",
};

// Demo sequences - each shows a different feature
const SEQUENCES = [
  {
    command: "yt-api list videos --mine",
    output: "json",
    description: "JSON Output",
  },
  {
    command: "yt-api list videos -o table",
    output: "table",
    description: "Table Format",
  },
  {
    command: "yt-api upload video.mp4",
    output: "upload",
    description: "Video Upload",
  },
  {
    command: 'yt-api search "coding" | jq',
    output: "search",
    description: "Pipe to Tools",
  },
] as const;

export const YtCliDemo: React.FC = () => {
  const frame = useCurrentFrame();
  const { fps, durationInFrames } = useVideoConfig();

  // Each sequence lasts about 3 seconds (90 frames at 30fps)
  const framesPerSequence = Math.floor(durationInFrames / SEQUENCES.length);
  const currentSequenceIndex = Math.floor(frame / framesPerSequence) % SEQUENCES.length;
  const frameInSequence = frame % framesPerSequence;

  const currentSequence = SEQUENCES[currentSequenceIndex];

  // Animation timing within each sequence
  const typewriterDuration = 20;
  const outputDelay = 25;

  return (
    <AbsoluteFill
      style={{
        background: `linear-gradient(135deg, ${COLORS.gradientStart} 0%, #CC0000 50%, ${COLORS.gradientEnd} 100%)`,
        fontFamily: '"SF Mono", Monaco, "Courier New", monospace',
      }}
    >
      {/* Title */}
      <div
        style={{
          position: "absolute",
          top: 48,
          left: 0,
          right: 0,
          textAlign: "center",
          zIndex: 10,
        }}
      >
        <h1
          style={{
            fontSize: 64,
            fontWeight: 700,
            color: COLORS.text,
            margin: 0,
            letterSpacing: "-0.02em",
            textShadow: "0 3px 12px rgba(0,0,0,0.3)",
          }}
        >
          <span style={{ color: "#fff" }}>yt-api</span> CLI
        </h1>
        <p
          style={{
            fontSize: 24,
            color: COLORS.text,
            opacity: 0.8,
            marginTop: 8,
            fontWeight: 400,
          }}
        >
          YouTube Data API from the command line
        </p>
      </div>

      {/* Terminal Window */}
      <div
        style={{
          position: "absolute",
          top: 195,
          left: "50%",
          transform: "translateX(-50%)",
          width: 1000,
        }}
      >
        <TerminalWindow>
          {/* Command Line */}
          <div style={{ marginBottom: 30, fontSize: 28 }}>
            <span style={{ color: COLORS.accent2, marginRight: 14, fontWeight: 600 }}>$</span>
            <TypewriterText
              text={currentSequence.command}
              startFrame={3}
              duration={typewriterDuration}
              frameInSequence={frameInSequence}
              color={COLORS.command}
            />
            <Cursor
              visible={frameInSequence >= 3 && frameInSequence < typewriterDuration + 3}
              color={COLORS.command}
            />
          </div>

          {/* Output */}
          {frameInSequence >= outputDelay && (
            <OutputDisplay
              type={currentSequence.output}
              fadeInProgress={1}
            />
          )}
        </TerminalWindow>
      </div>

      {/* Feature indicator */}
      <div
        style={{
          position: "absolute",
          bottom: 30,
          left: "50%",
          transform: "translateX(-50%)",
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          gap: 18,
        }}
      >
        {/* Feature label */}
        <div
          style={{
            fontSize: 26,
            color: COLORS.text,
            fontWeight: 600,
            letterSpacing: "0.08em",
            textTransform: "uppercase",
            textShadow: "0 3px 12px rgba(0,0,0,0.3)",
          }}
        >
          {currentSequence.description}
        </div>

        {/* Progress dots */}
        <div style={{ display: "flex", gap: 18 }}>
          {SEQUENCES.map((_, index) => {
            const isActive = index === currentSequenceIndex;
            const dotScale = isActive
              ? spring({
                  frame: frameInSequence,
                  fps,
                  config: { damping: 20, stiffness: 200, mass: 0.3 },
                })
              : 1;

            return (
              <div
                key={index}
                style={{
                  width: isActive ? 54 : 15,
                  height: 15,
                  borderRadius: 8,
                  backgroundColor: isActive ? COLORS.accent2 : "#fff",
                  opacity: isActive ? 1 : 0.4,
                  transform: `scale(${dotScale})`,
                  transition: "width 0.3s ease",
                }}
              />
            );
          })}
        </div>
      </div>
    </AbsoluteFill>
  );
};

// Blinking cursor component
interface CursorProps {
  visible: boolean;
  color: string;
}

const Cursor: React.FC<CursorProps> = ({ visible, color }) => {
  const frame = useCurrentFrame();
  const blinkVisible = Math.floor(frame / 15) % 2 === 0;

  if (!visible) return null;

  return (
    <span
      style={{
        display: "inline-block",
        width: 3,
        height: 28,
        backgroundColor: color,
        marginLeft: 4,
        opacity: blinkVisible ? 1 : 0,
        verticalAlign: "middle",
      }}
    />
  );
};
