import type { ReactNode } from 'react';

import { TextLink } from '@/components/text-link';

import claude from '../../../images/apps/claude.svg';
import claudeCode from '../../../images/apps/claude-code.svg';
import grokBuild from '../../../images/apps/grok-build.svg';
import openaiBlack from '../../../images/apps/openai-black.svg';
import openaiWhite from '../../../images/apps/openai-white.svg';
import vscode from '../../../images/apps/vscode.svg';

export type Step = { text: ReactNode; code?: string; label?: string };

export type Logo = {
    src: string;
    /** The file for the dark theme, when the other one would disappear in it. */
    dark?: string;
    /** The file has empty space around the logo, half its width in all. */
    spaced?: boolean;
};

export type Guide = {
    name: string;
    kind: string;
    /** Where the files are from, and the owners' rules: resources/images/apps/SOURCES.md. */
    logo?: Logo;
    /** Who can do this, or what comes with it. */
    note?: string;
    steps: (url: string) => Step[];
};

function External({ href, children }: { href: string; children: ReactNode }) {
    return (
        <a
            href={href}
            target="_blank"
            rel="noopener noreferrer"
            className="text-brand underline underline-offset-2 hover:decoration-current"
        >
            {children}
        </a>
    );
}

const openai: Logo = { src: openaiBlack, dark: openaiWhite, spaced: true };

const allow = 'Your browser opens. Log in here if it asks, and choose Allow.';

// From each app's own documentation, read on 2026-12-23. Check again when someone says a step is wrong:
// Claude         support.claude.com/en/articles/11175166
// Claude Code    code.claude.com/docs/en/mcp
// ChatGPT        help.openai.com/en/articles/12584461
// Codex          developers.openai.com/codex/mcp
// VS Code        code.visualstudio.com/docs/copilot/customization/mcp-servers
// Grok Build     docs.grok.com/build/agents-window/mcp. It was called Cursor until 2026-11-30 and still uses its
//                folder. It signs in only with dynamic client registration, which we don't have, so it gets a key.
export const guides: Guide[] = [
    {
        name: 'Claude',
        kind: 'Chat app',
        logo: { src: claude },
        note: 'On a Team or Enterprise plan, an owner of the organization adds it once. Everyone else then finds it under Connectors and chooses Connect.',
        steps: (url) => [
            {
                text: (
                    <>
                        Open <External href="https://claude.ai/customize/connectors">Connectors</External> in Claude.
                        Choose Add, then Add custom connector.
                    </>
                ),
            },
            {
                text: 'Paste this address and choose Continue. Keep the sign-in method Claude picks, and choose Add.',
                code: url,
                label: 'address',
            },
            { text: 'Log in here when Claude asks, and choose Allow.' },
        ],
    },
    {
        name: 'Claude Code',
        kind: 'Terminal',
        logo: { src: claudeCode },
        steps: (url) => [
            {
                text: 'Run this in your terminal. It works in all your projects.',
                code: `claude mcp add --transport http --scope user agentsrouter ${url}`,
                label: 'command',
            },
            { text: `Then sign in. ${allow}`, code: 'claude mcp login agentsrouter', label: 'command' },
        ],
    },
    {
        name: 'ChatGPT',
        kind: 'Chat app',
        logo: openai,
        note: 'OpenAI offers this on Business, Enterprise and Edu plans, on the web. Your ChatGPT workspace may only let admins add it.',
        steps: (url) => [
            {
                text: (
                    <>
                        Open <External href="https://chatgpt.com/plugins">Plugins</External> in ChatGPT. Choose the plus
                        button, then Add custom MCP server.
                    </>
                ),
            },
            {
                text: 'Name it AgentsRouter, paste this address as the server URL, and choose OAuth.',
                code: url,
                label: 'address',
            },
            { text: 'Confirm the warning and choose Create as a plugin. Log in here when it asks, and choose Allow.' },
            { text: 'In a new chat, type @ and pick AgentsRouter.' },
        ],
    },
    {
        name: 'Codex',
        kind: 'Terminal',
        logo: openai,
        note: 'The Codex app and editor extension share this setup. Restart them to see it.',
        steps: (url) => [
            {
                text: 'Run this in your terminal.',
                code: `codex mcp add agentsrouter --url ${url}`,
                label: 'command',
            },
            {
                text: `Sign in, if it didn't ask you to already. ${allow}`,
                code: 'codex mcp login agentsrouter',
                label: 'command',
            },
        ],
    },
    {
        name: 'Visual Studio Code',
        kind: 'Code editor',
        logo: { src: vscode },
        steps: (url) => [
            { text: 'Open the Command Palette, run “MCP: Add Server” and choose HTTP.' },
            { text: 'Paste this address, and name it agentsrouter.', code: url, label: 'address' },
            { text: 'Log in here when VS Code asks, and choose Allow.' },
        ],
    },
    {
        name: 'Grok Build',
        kind: 'Formerly Cursor',
        logo: { src: grokBuild },
        note: 'It can’t sign in to AgentsRouter yet, so it uses an API key.',
        steps: (url) => [
            {
                text: (
                    <>
                        Create an <TextLink href="/keys">API key</TextLink>, and save it as AGENTSROUTER_API_KEY in your
                        shell profile.
                    </>
                ),
            },
            {
                text: 'Add this to ~/.cursor/mcp.json. If the file has servers already, add only the agentsrouter part.',
                code: JSON.stringify(
                    {
                        mcpServers: {
                            agentsrouter: { url, headers: { Authorization: 'Bearer ${env:AGENTSROUTER_API_KEY}' } },
                        },
                    },
                    null,
                    2,
                ),
                label: 'settings',
            },
            { text: 'Restart Grok Build.' },
        ],
    },
    {
        name: 'Another app',
        kind: 'Anything that supports MCP',
        steps: (url) => [
            { text: 'Add a remote MCP server with this address.', code: url, label: 'address' },
            {
                text: (
                    <>
                        Sign in if the app offers it. If it can’t, send an <TextLink href="/keys">API key</TextLink> in
                        this header.
                    </>
                ),
                code: 'Authorization: Bearer YOUR_API_KEY',
                label: 'header',
            },
        ],
    },
];
