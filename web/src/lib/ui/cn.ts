import { type ClassValue, clsx } from 'clsx';
import { extendTailwindMerge } from 'tailwind-merge';
import { createTV } from 'tailwind-variants/config';

export const TW_MERGE_CONFIG = {
	extend: {
		classGroups: {
			'font-size': [
				{
					text: ['micro', 'caption', 'body', 'title']
				}
			],
			rounded: [
				{
					rounded: ['tile', 'panel', 'sheet']
				}
			]
		}
	}
};

export const tv = createTV({ twMergeConfig: TW_MERGE_CONFIG });

const twMerge = extendTailwindMerge(TW_MERGE_CONFIG);

export function cn(...inputs: ClassValue[]): string {
	return twMerge(clsx(inputs));
}

export type WithoutChild<T> = T extends { child?: unknown } ? Omit<T, 'child'> : T;
export type WithoutChildren<T> = T extends { children?: unknown } ? Omit<T, 'children'> : T;
export type WithoutChildrenOrChild<T> = WithoutChildren<WithoutChild<T>>;
export type WithElementRef<T, U extends HTMLElement = HTMLElement> = T & { ref?: U | null };
