import React from 'react';
import {interpolate, useCurrentFrame} from 'remotion';

interface TerminalLineProps {
	startFrame: number;
	duration?: number;
	prompt?: string;
	command?: string;
	color?: string;
	children?: React.ReactNode;
}

export const TerminalLine: React.FC<TerminalLineProps> = ({
	startFrame,
	duration = 20,
	prompt = '$',
	command,
	color = '#f0f0f0',
	children,
}) => {
	const frame = useCurrentFrame();
	const relativeFrame = frame - startFrame;

	if (relativeFrame < 0) return null;

	const commandProgress = interpolate(
		relativeFrame,
		[0, duration],
		[0, command?.length || 0],
		{
			extrapolateRight: 'clamp',
		}
	);

	const visibleCommand = command?.slice(0, Math.floor(commandProgress)) || '';
	const showCursor =
		relativeFrame < duration && Math.floor(relativeFrame / 10) % 2 === 0;

	const showOutput = relativeFrame > duration;

	return (
		<div style={{marginBottom: 12}}>
			{command && (
				<div style={{display: 'flex', gap: 10, alignItems: 'center'}}>
					<span style={{color: '#FF0000', fontWeight: 700, fontSize: 22}}>
						{prompt}
					</span>
					<span style={{color, fontSize: 19}}>
						{visibleCommand}
						{showCursor && (
							<span style={{opacity: 0.9, marginLeft: 2}}>▊</span>
						)}
					</span>
				</div>
			)}
			{showOutput && children}
		</div>
	);
};
