import { usePoll } from '@inertiajs/react';

export function Poll({ only, interval = 4000 }: { only: string[]; interval?: number }) {
    usePoll(interval, { only });

    return null;
}
