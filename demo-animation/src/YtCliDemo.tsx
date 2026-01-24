import React from 'react';
import {interpolate, useCurrentFrame} from 'remotion';
import {MacWindow} from './MacWindow';
import {TerminalLine} from './TerminalLine';
import {JsonOutput} from './JsonOutput';

export const YtCliDemo: React.FC = () => {
	const frame = useCurrentFrame();

	const titleOpacity = interpolate(frame, [5, 12], [0, 1], {
		extrapolateRight: 'clamp',
	});

	const footerOpacity = interpolate(frame, [380, 390], [0, 1], {
		extrapolateRight: 'clamp',
	});

	// Upload progress animation
	const uploadProgress = interpolate(frame, [125, 140], [0, 100], {
		extrapolateRight: 'clamp',
		extrapolateLeft: 'clamp',
	});

	const progressBarWidth = Math.floor((uploadProgress / 100) * 20);
	const progressBar =
		'█'.repeat(progressBarWidth) + '░'.repeat(20 - progressBarWidth);

	return (
		<MacWindow>
			{/* Title */}
			<div
				style={{
					fontSize: 32,
					fontWeight: 800,
					color: '#fff',
					marginBottom: 20,
					fontFamily: '"Berkeley Mono Variable", system-ui',
					letterSpacing: '-0.5px',
					opacity: titleOpacity,
				}}
			>
				<span style={{color: '#FF0000'}}>yt-api</span> CLI
			</div>

			{/* Command 1: Help */}
			<TerminalLine
				startFrame={12}
				duration={12}
				prompt="$"
				command="yt-api --help"
				color="#4FC3F7"
			>
				<div style={{marginTop: 8, color: '#999', fontSize: 18}}>
					{frame >= 26 && <div>list, insert, update, delete, upload, search...</div>}
				</div>
			</TerminalLine>

			{/* Command 2: List with JSON */}
			<TerminalLine
				startFrame={45}
				duration={14}
				prompt="$"
				command="yt-api list videos --mine"
				color="#FFD600"
			>
				<JsonOutput
					startFrame={61}
					lines={[
						{text: '{', color: '#4FC3F7', indent: 0},
						{text: '"items": [', color: '#4FC3F7', indent: 1},
						{text: '{"id": "dQw4w9WgXcQ",', color: '#81C784', indent: 2},
						{text: '"title": "My Video",', color: '#81C784', indent: 2},
						{text: '"views": "1,234,567"}', color: '#81C784', indent: 2},
						{text: ']', color: '#4FC3F7', indent: 1},
						{text: '}', color: '#4FC3F7', indent: 0},
					]}
				/>
			</TerminalLine>

			{/* Command 3: Upload with progress */}
			<TerminalLine
				startFrame={100}
				duration={18}
				prompt="$"
				command="yt-api upload video ./video.mp4 --title 'My Video'"
				color="#00E676"
			>
				<div style={{marginTop: 8}}>
					{frame >= 125 && (
						<div style={{color: '#00E676', fontSize: 18, marginBottom: 4}}>
							Uploading... {progressBar} {Math.floor(uploadProgress)}%
						</div>
					)}
					{frame >= 144 && (
						<div style={{color: '#888', fontSize: 18}}>
							<div>Video uploaded: abc123xyz</div>
						</div>
					)}
				</div>
			</TerminalLine>

			{/* Command 4: Table output */}
			<TerminalLine
				startFrame={165}
				duration={16}
				prompt="$"
				command="yt-api list videos --mine -o table"
				color="#E040FB"
			>
				{frame >= 183 && (
					<div style={{marginTop: 8, color: '#fff', fontSize: 17}}>
						<div style={{color: '#666'}}>ID           TITLE       VIEWS</div>
						<div style={{marginTop: 3}}>dQw4w9Wg...  My Video    1.2M</div>
						<div>abc123xy...  Tutorial    523K</div>
					</div>
				)}
			</TerminalLine>

			{/* Command 5: Pipe to jq */}
			<TerminalLine
				startFrame={220}
				duration={20}
				prompt="$"
				command='yt-api search --query "coding" | jq ".items[0].title"'
				color="#FF6E40"
			>
				{frame >= 242 && (
					<div style={{marginTop: 8, color: '#81C784', fontSize: 18}}>
						"Learn to Code in 10 Minutes"
					</div>
				)}
			</TerminalLine>

			{/* Command 6: Auth */}
			<TerminalLine
				startFrame={275}
				duration={14}
				prompt="$"
				command="yt-api auth status"
				color="#FFD600"
			>
				<JsonOutput
					startFrame={291}
					lines={[
						{text: '{', color: '#4FC3F7', indent: 0},
						{text: '"authenticated": true,', color: '#81C784', indent: 1},
						{text: '"auth_type": "oauth"', color: '#81C784', indent: 1},
						{text: '}', color: '#4FC3F7', indent: 0},
					]}
				/>
			</TerminalLine>

			{/* Footer */}
			<div
				style={{
					marginTop: 'auto',
					paddingTop: 10,
					fontSize: 17,
					color: '#fff',
					textAlign: 'center',
					fontFamily: '"Berkeley Mono Variable", system-ui',
					opacity: footerOpacity,
					fontWeight: 500,
				}}
			>
				github.com/nerveband/youtube-api-cli
			</div>
		</MacWindow>
	);
};
