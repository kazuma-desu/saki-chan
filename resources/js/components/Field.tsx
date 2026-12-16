import { useId } from 'react';
import type { InputHTMLAttributes, ReactNode } from 'react';

export const inputClass =
    'min-h-9 min-w-0 rounded-md border border-edge bg-canvas px-3 text-sm text-fg placeholder:text-subtle hover:border-muted disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-danger pointer-coarse:min-h-11';

interface Control {
    id: string;
    'aria-invalid': true | undefined;
    'aria-describedby': string | undefined;
}

interface FieldProps {
    label: string;
    error?: string;
    hint?: ReactNode;
    children: (control: Control) => ReactNode;
}

export function Field({ label, error, hint, children }: FieldProps) {
    const id = useId();
    const describedBy = error ? `${id}-error` : hint ? `${id}-hint` : undefined;

    return (
        <div className="flex min-w-0 flex-col gap-1.5">
            <label htmlFor={id} className="text-xs font-medium text-muted">
                {label}
            </label>
            {children({ id, 'aria-invalid': error ? true : undefined, 'aria-describedby': describedBy })}
            {error ? (
                <p id={`${id}-error`} className="measure text-xs text-danger">
                    {error}
                </p>
            ) : (
                hint && (
                    <p id={`${id}-hint`} className="measure text-xs text-subtle">
                        {hint}
                    </p>
                )
            )}
        </div>
    );
}

interface CheckboxProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> {
    label: ReactNode;
    hint?: ReactNode;
}

export function Checkbox({ label, hint, ...input }: CheckboxProps) {
    return (
        <label className="flex min-h-9 items-start gap-3 py-2 pointer-coarse:min-h-11">
            <input type="checkbox" {...input} className="mt-0.5 size-4 shrink-0 accent-accent" />
            <span className="flex flex-col gap-0.5">
                <span>{label}</span>
                {hint && <span className="text-xs text-subtle">{hint}</span>}
            </span>
        </label>
    );
}
