import { initials, inkOn } from '@/lib/format';

interface AvatarProps {
    profile: { name: string; color: string };
    className?: string;
}

export function Avatar({ profile, className = 'size-7 text-xs' }: AvatarProps) {
    return (
        <span
            aria-hidden
            style={{ backgroundColor: profile.color }}
            className={`flex shrink-0 items-center justify-center rounded-md font-semibold ${inkOn(profile.color)} ${className}`}
        >
            {initials(profile.name)}
        </span>
    );
}
