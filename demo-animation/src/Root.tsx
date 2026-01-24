import {Composition} from 'remotion';
import {YtCliDemo} from './YtCliDemo';

export const RemotionRoot: React.FC = () => {
	return (
		<>
			<Composition
				id="YtCliDemo"
				component={YtCliDemo}
				durationInFrames={360}
				fps={30}
				width={800}
				height={600}
			/>
		</>
	);
};
