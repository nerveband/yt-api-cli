import React from "react";

interface OutputDisplayProps {
  type: "help" | "json" | "upload" | "table" | "search" | "auth";
  fadeInProgress: number;
}

const COLORS = {
  command: "#4FC3F7",
  string: "#81C784",
  number: "#FFD600",
  key: "#4FC3F7",
  bracket: "#E040FB",
  active: "#00E676",
  muted: "#888",
};

export const OutputDisplay: React.FC<OutputDisplayProps> = ({
  type,
  fadeInProgress,
}) => {
  return (
    <div
      style={{
        opacity: fadeInProgress,
        transform: `translateY(${(1 - fadeInProgress) * 8}px)`,
      }}
    >
      {type === "help" && <HelpOutput />}
      {type === "json" && <JsonOutput />}
      {type === "upload" && <UploadOutput />}
      {type === "table" && <TableOutput />}
      {type === "search" && <SearchOutput />}
      {type === "auth" && <AuthOutput />}
    </div>
  );
};

const HelpOutput: React.FC = () => (
  <div style={{ fontSize: 26, color: COLORS.muted }}>
    <div>list, insert, update, delete, upload, search...</div>
  </div>
);

const JsonOutput: React.FC = () => (
  <pre
    style={{
      margin: 0,
      fontFamily: "inherit",
      fontSize: 26,
      lineHeight: 1.5,
    }}
  >
    <span style={{ color: COLORS.bracket }}>{"{"}</span>
    {"\n  "}
    <span style={{ color: COLORS.key }}>"items"</span>
    <span style={{ color: "#e0e0e0" }}>: </span>
    <span style={{ color: COLORS.bracket }}>{"["}</span>
    {"\n    "}
    <span style={{ color: COLORS.bracket }}>{"{"}</span>
    <span style={{ color: COLORS.key }}>"id"</span>
    <span style={{ color: "#e0e0e0" }}>: </span>
    <span style={{ color: COLORS.string }}>"dQw4w9WgXcQ"</span>
    <span style={{ color: "#e0e0e0" }}>,</span>
    {"\n     "}
    <span style={{ color: COLORS.key }}>"title"</span>
    <span style={{ color: "#e0e0e0" }}>: </span>
    <span style={{ color: COLORS.string }}>"My Video"</span>
    <span style={{ color: "#e0e0e0" }}>,</span>
    {"\n     "}
    <span style={{ color: COLORS.key }}>"views"</span>
    <span style={{ color: "#e0e0e0" }}>: </span>
    <span style={{ color: COLORS.number }}>"1,234,567"</span>
    <span style={{ color: COLORS.bracket }}>{"}"}</span>
    {"\n  "}
    <span style={{ color: COLORS.bracket }}>{"]"}</span>
    {"\n"}
    <span style={{ color: COLORS.bracket }}>{"}"}</span>
  </pre>
);

const UploadOutput: React.FC = () => (
  <div style={{ fontSize: 26 }}>
    <div style={{ color: COLORS.active, marginBottom: 10 }}>
      Uploading... ████████████████████ 100%
    </div>
    <div style={{ color: COLORS.muted }}>
      Video uploaded: abc123xyz
    </div>
  </div>
);

const TableOutput: React.FC = () => (
  <div style={{ fontSize: 24 }}>
    <div style={{ color: "#666", marginBottom: 10 }}>ID           TITLE       VIEWS</div>
    <div style={{ color: "#fff" }}>
      <div>dQw4w9Wg...  My Video    1.2M</div>
      <div>abc123xy...  Tutorial    523K</div>
    </div>
  </div>
);

const SearchOutput: React.FC = () => (
  <div style={{ fontSize: 26, color: COLORS.string }}>
    "Learn to Code in 10 Minutes"
  </div>
);

const AuthOutput: React.FC = () => (
  <pre
    style={{
      margin: 0,
      fontFamily: "inherit",
      fontSize: 26,
      lineHeight: 1.5,
    }}
  >
    <span style={{ color: COLORS.bracket }}>{"{"}</span>
    {"\n  "}
    <span style={{ color: COLORS.key }}>"authenticated"</span>
    <span style={{ color: "#e0e0e0" }}>: </span>
    <span style={{ color: COLORS.active }}>true</span>
    <span style={{ color: "#e0e0e0" }}>,</span>
    {"\n  "}
    <span style={{ color: COLORS.key }}>"auth_type"</span>
    <span style={{ color: "#e0e0e0" }}>: </span>
    <span style={{ color: COLORS.string }}>"oauth"</span>
    {"\n"}
    <span style={{ color: COLORS.bracket }}>{"}"}</span>
  </pre>
);
