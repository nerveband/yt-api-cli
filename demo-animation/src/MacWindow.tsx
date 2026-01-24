import React from 'react';
import {AbsoluteFill, interpolate, useCurrentFrame} from 'remotion';

export const MacWindow: React.FC<{children: React.ReactNode}> = ({
	children,
}) => {
	const frame = useCurrentFrame();
	const windowScale = interpolate(frame, [0, 15], [0.95, 1], {
		extrapolateRight: 'clamp',
	});

	const windowOpacity = interpolate(frame, [0, 10], [0, 1], {
		extrapolateRight: 'clamp',
	});

	return (
		<AbsoluteFill
			style={{
				background: 'linear-gradient(135deg, #FF0000 0%, #CC0000 50%, #8B0000 100%)',
			}}
		>
			<div
				style={{
					position: 'absolute',
					top: '50%',
					left: '50%',
					transform: `translate(-50%, -50%) scale(${windowScale})`,
					width: '85%',
					height: '80%',
					backgroundColor: '#1a1a1a',
					borderRadius: 16,
					boxShadow:
						'0 30px 80px rgba(0, 0, 0, 0.5), 0 0 0 1px rgba(255, 255, 255, 0.05)',
					overflow: 'hidden',
					opacity: windowOpacity,
				}}
			>
				{/* macOS window controls */}
				<div
					style={{
						height: 50,
						backgroundColor: '#2a2a2a',
						borderBottom: '1px solid #3a3a3a',
						display: 'flex',
						alignItems: 'center',
						paddingLeft: 20,
						gap: 10,
					}}
				>
					<div
						style={{
							width: 14,
							height: 14,
							borderRadius: '50%',
							backgroundColor: '#ff5f56',
							border: '1px solid rgba(0, 0, 0, 0.1)',
						}}
					/>
					<div
						style={{
							width: 14,
							height: 14,
							borderRadius: '50%',
							backgroundColor: '#ffbd2e',
							border: '1px solid rgba(0, 0, 0, 0.1)',
						}}
					/>
					<div
						style={{
							width: 14,
							height: 14,
							borderRadius: '50%',
							backgroundColor: '#27c93f',
							border: '1px solid rgba(0, 0, 0, 0.1)',
						}}
					/>
					<div
						style={{
							marginLeft: 'auto',
							marginRight: 20,
							fontSize: 16,
							color: '#888',
							fontFamily: 'system-ui',
						}}
					>
						terminal
					</div>
				</div>
				{/* Terminal content */}
				<div
					style={{
						padding: '35px 45px',
						fontFamily: '"Berkeley Mono Variable", "Berkeley Mono", "SF Mono", Monaco, "Courier New", monospace',
						fontSize: 20,
						lineHeight: 1.4,
						color: '#f0f0f0',
						height: 'calc(100% - 50px)',
						overflow: 'hidden',
						display: 'flex',
						flexDirection: 'column',
					}}
				>
					{children}
				</div>
			</div>
		</AbsoluteFill>
	);
};
