import {Composition} from 'remotion';
import {YtCliDemo} from './YtCliDemo';

export const RemotionRoot: React.FC = () => {
	return (
		<>
			<Composition
				id="YtCliDemo"
				component={YtCliDemo}
				durationInFrames={420}
				fps={30}
				width={1920}
				height={1280}
			/>
		</>
	);
};
