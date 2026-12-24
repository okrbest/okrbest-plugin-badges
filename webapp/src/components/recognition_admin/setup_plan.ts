import type {SaveTeamRecognitionSettings, TeamRecognitionSettings} from 'types/recognition';

// What the setup screen saves when the admin finishes it (specs/031-onboarding). The choices
// stay on the screen until then; this file turns them into requests and keeps track of which
// ones went through, so trying again repeats only what failed.

// SetupValue is a company value to add, in the admin's language.
export type SetupValue = {
    key: string;
    emoji: string;
    name: string;
    description: string;
};

// SetupChoices are what the admin picked. A step that was skipped leaves its part as it is.
export type SetupChoices = {

    // channel is the recognition channel; null leaves the saved one.
    channel: {id: string; label: string} | null;

    // values are the examples to add.
    values: SetupValue[];

    // points turns points on or off; null leaves the setting.
    points: boolean | null;

    // badges adds the starter badge set.
    badges: boolean;
};

export type SetupTask = 'settings' | 'values' | 'badges';
export type TaskState = 'idle' | 'saving' | 'done' | 'failed' | 'skipped';
export type SetupProgress = Record<SetupTask, TaskState>;

// SetupRow is a line of the summary. The channel and points are saved together.
export type SetupRow = 'channel' | 'values' | 'points' | 'badges';

export type SetupIO = {
    saveSettings: (body: SaveTeamRecognitionSettings) => Promise<unknown>;
    addValue: (value: SetupValue) => Promise<unknown>;
    addStarterBadges: () => Promise<unknown>;

    // alreadyThere says a value could not be added because the team has one of that name.
    alreadyThere?: (err: unknown) => boolean;

    // reason is what to tell the admin about a failure; empty when there is nothing to add.
    reason?: (err: unknown) => string;
};

// SetupProblems says, for the tasks that failed, why.
export type SetupProblems = Partial<Record<SetupTask, string>>;

// settingsRequest changes only the channel and whether points are on. The settings are saved
// even when both were skipped: that is what marks the team as set up.
export function settingsRequest(settings: TeamRecognitionSettings, choices: SetupChoices): SaveTeamRecognitionSettings {
    const body: SaveTeamRecognitionSettings = {
        recognition_channel_id: choices.channel?.id ?? settings.recognition_channel?.id ?? null,
        timezone: settings.timezone,
    };
    if (choices.points !== null && settings.points) {
        body.points = {...settings.points, enabled: choices.points};
    }
    return body;
}

export function initialProgress(choices: SetupChoices): SetupProgress {
    return {
        settings: 'idle',
        values: choices.values.length > 0 ? 'idle' : 'skipped',
        badges: choices.badges ? 'idle' : 'skipped',
    };
}

// rowState is the state of a summary line.
export function rowState(row: SetupRow, choices: SetupChoices, progress: SetupProgress): TaskState {
    switch (row) {
    case 'channel':
        return choices.channel ? progress.settings : 'skipped';
    case 'points':
        return choices.points === null ? 'skipped' : progress.settings;
    default:
        return progress[row];
    }
}

export function setupFailed(progress: SetupProgress): boolean {
    return Object.values(progress).includes('failed');
}

export function setupFinished(progress: SetupProgress): boolean {
    return Object.values(progress).every((state) => state === 'done' || state === 'skipped');
}

// runSetup does the tasks that are not done yet, one after the other, and goes on after a
// failure. added holds the names of the values already made, across tries.
export async function runSetup(
    io: SetupIO,
    settings: TeamRecognitionSettings,
    choices: SetupChoices,
    from: SetupProgress,
    added: Set<string>,
    onChange: (progress: SetupProgress, problems: SetupProblems) => void,
): Promise<SetupProgress> {
    let progress = {...from};
    const problems: SetupProblems = {};
    const set = (task: SetupTask, state: TaskState, err?: unknown) => {
        progress = {...progress, [task]: state};
        delete problems[task];
        const why = state === 'failed' && err !== undefined && io.reason ? io.reason(err) : '';
        if (why) {
            problems[task] = why;
        }
        onChange(progress, {...problems});
    };
    const todo = (task: SetupTask) => progress[task] === 'idle' || progress[task] === 'failed';

    if (todo('settings')) {
        set('settings', 'saving');
        try {
            await io.saveSettings(settingsRequest(settings, choices));
            set('settings', 'done');
        } catch (err) {
            set('settings', 'failed', err);
        }
    }
    if (todo('values')) {
        set('values', 'saving');
        let failed = false;
        let why: unknown;
        for (const value of choices.values) {
            if (added.has(value.name)) {
                continue;
            }
            try {
                // One at a time, so they keep the order they are shown in.
                // eslint-disable-next-line no-await-in-loop
                await io.addValue(value);
                added.add(value.name);
            } catch (err) {
                if (io.alreadyThere?.(err)) {
                    // Someone added it in the meantime: it is there, which is what was asked.
                    added.add(value.name);
                } else {
                    failed = true;
                    why = why ?? err;
                }
            }
        }
        set('values', failed ? 'failed' : 'done', why);
    }
    if (todo('badges')) {
        set('badges', 'saving');
        try {
            await io.addStarterBadges();
            set('badges', 'done');
        } catch (err) {
            set('badges', 'failed', err);
        }
    }
    return progress;
}

// needsSetup says the setup screen is offered: to an admin of a team whose settings were never
// saved.
export function needsSetup(settings: TeamRecognitionSettings): boolean {
    return settings.can_manage && settings.updated_at === 0;
}

// SetupGate says whether the setup screen is in place of the tabs. It is decided when a team's
// settings first arrive, so finishing the steps (which saves the settings) does not close them
// before they say what to do next.
export type SetupGate = 'unknown' | 'open' | 'closed';

export type SetupGateEvent =
    | {type: 'team'}
    | {type: 'settings'; settings: TeamRecognitionSettings}
    | {type: 'close'}
    | {type: 'reopen'};

export function nextGate(now: SetupGate, event: SetupGateEvent): SetupGate {
    switch (event.type) {
    case 'team':
        return 'unknown';
    case 'settings':
        if (now !== 'unknown') {
            return now;
        }
        return needsSetup(event.settings) ? 'open' : 'closed';
    case 'close':
        return 'closed';
    default:
        return 'open';
    }
}
