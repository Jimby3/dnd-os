export type Response = 'yes' | 'maybe' | 'no';

export type RSVP = { account_id: string; display_name: string; response: Response };

export type GameSession = {
	id: string;
	title: string;
	starts_at: string;
	ends_at: string | null;
	notes: string;
	status: 'scheduled' | 'cancelled';
	rsvps: RSVP[];
};

export const rsvpOptions: { value: Response; label: string; short?: string; summary: string }[] = [
	{ value: 'yes', label: 'Going', summary: 'going' },
	{ value: 'maybe', label: 'Maybe', summary: 'maybe' },
	{ value: 'no', label: "Can't make it", short: "Can't go", summary: "can't make it" }
];

export function rsvpSummary(answers: RSVP[], memberCount: number) {
	const summary = rsvpOptions.flatMap(({ value, summary }) => {
		const count = answers.filter((answer) => answer.response === value).length;
		return count ? [`${count} ${summary}`] : [];
	});
	const unanswered = memberCount - answers.length;
	if (unanswered > 0) summary.push(`${unanswered} not answered`);
	return summary.join(' · ');
}

export function sessionLength(session: GameSession) {
	if (!session.ends_at) return '';
	const minutes = Math.round((Date.parse(session.ends_at) - Date.parse(session.starts_at)) / 60000);
	if (minutes % 60) return `${minutes} min`;
	return minutes === 60 ? '1 hour' : `${minutes / 60} hours`;
}

export function nextSessionTitle(sessions: GameSession[]) {
	const titles = new Set(sessions.map((session) => session.title));
	let number = 1;
	while (titles.has(`Session ${number}`)) number++;
	return `Session ${number}`;
}
