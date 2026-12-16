import { router } from '@inertiajs/react';
import { LoaderCircle } from 'lucide-react';
import { useState } from 'react';
import type { ButtonHTMLAttributes } from 'react';

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger';
type Size = 'md' | 'sm' | 'icon';

const variants: Record<Variant, string> = {
    primary: 'bg-accent text-on-accent hover:bg-accent/90 active:bg-accent/80',
    secondary: 'border border-edge bg-raised text-fg hover:bg-fg/10 active:bg-fg/15',
    ghost: 'text-muted hover:bg-fg/8 hover:text-fg active:bg-fg/12',
    danger: 'border border-danger/60 text-danger hover:bg-danger/12 active:bg-danger/20',
};

const sizes: Record<Size, string> = {
    md: 'min-h-9 px-4 text-sm pointer-coarse:min-h-11',
    sm: 'min-h-8 px-3 text-xs pointer-coarse:min-h-11',
    icon: 'size-9 pointer-coarse:size-11',
};

export function buttonClass(variant: Variant = 'secondary', size: Size = 'md'): string {
    return `relative inline-flex shrink-0 items-center justify-center gap-2 rounded-md font-medium whitespace-nowrap transition-colors duration-150 disabled:cursor-not-allowed disabled:opacity-50 aria-disabled:cursor-not-allowed aria-disabled:opacity-50 ${variants[variant]} ${sizes[size]}`;
}

export const textLinkClass = 'inline-flex min-h-6 items-center wrap-anywhere underline';

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: Variant;
    size?: Size;
    processing?: boolean;
}

export function Button({
    variant = 'secondary',
    size = 'md',
    processing = false,
    className = '',
    children,
    ...props
}: ButtonProps) {
    return (
        <button
            type="button"
            {...props}
            disabled={props.disabled || processing}
            aria-busy={processing || undefined}
            className={`${buttonClass(variant, size)} ${className}`}
        >
            <span className={`inline-flex items-center gap-2 ${processing ? 'invisible' : ''}`}>{children}</span>
            {processing && <LoaderCircle aria-hidden className="absolute inset-0 m-auto size-4 animate-spin" />}
        </button>
    );
}

interface ActionButtonProps extends Omit<ButtonProps, 'onClick' | 'processing'> {
    href: string;
    method?: 'post' | 'put' | 'delete';
    data?: Record<string, string | number | boolean | null>;
    onSuccess?: () => void;
    onFinish?: () => void;
}

export function ActionButton({ href, method = 'post', data, onSuccess, onFinish, ...props }: ActionButtonProps) {
    const [processing, setProcessing] = useState(false);

    return (
        <Button
            {...props}
            processing={processing}
            onClick={() =>
                router.visit(href, {
                    method,
                    data,
                    preserveScroll: true,
                    onStart: () => setProcessing(true),
                    onSuccess,
                    onFinish: () => {
                        setProcessing(false);
                        onFinish?.();
                    },
                })
            }
        />
    );
}
