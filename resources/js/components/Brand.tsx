export function Brand({ name }: { name: string }) {
    return (
        <span className="flex items-center gap-3">
            <span
                aria-hidden
                lang="ja"
                className="flex size-8 items-center justify-center rounded-sm bg-accent font-serif text-lg leading-none text-on-accent"
            >
                咲
            </span>
            <span className="font-serif text-2xl leading-none">{name}</span>
        </span>
    );
}
