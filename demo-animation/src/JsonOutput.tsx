import React from 'react';
import {interpolate, useCurrentFrame} from 'remotion';

interface JsonLine {
	text: string;
	color?: string;
	indent?: number;
}

interface JsonOutputProps {
	lines: JsonLine[];
	startFrame: number;
}

export const JsonOutput: React.FC<JsonOutputProps> = ({lines, startFrame}) => {
	const frame = useCurrentFrame();

	return (
		<div style={{marginTop: 12}}>
			{lines.map((line, i) => {
				const lineStart = startFrame + i * 2;
				const relativeFrame = frame - lineStart;

				if (relativeFrame < 0) return null;

				const opacity = interpolate(relativeFrame, [0, 4], [0, 1], {
					extrapolateRight: 'clamp',
				});

				const translateY = interpolate(relativeFrame, [0, 6], [10, 0], {
					extrapolateRight: 'clamp',
				});

				return (
					<div
						key={i}
						style={{
							opacity,
							transform: `translateY(${translateY}px)`,
							paddingLeft: (line.indent || 0) * 18,
							color: line.color || '#888',
							fontWeight: 400,
							fontSize: 18,
							lineHeight: 1.3,
						}}
					>
						{line.text}
					</div>
				);
			})}
		</div>
	);
};
