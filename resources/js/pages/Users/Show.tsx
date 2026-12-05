interface Props {
    user: {
        id: number;
        name: string;
        email: string;
    };
}

export default function Show({ user }: Props) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-white px-6 text-[#1b1b18]">
            <main className="w-full max-w-sm rounded-lg border border-[#1b1b18]/10 p-6">
                <h1 className="text-lg font-medium">{user.name}</h1>
                <p className="mt-1 text-sm text-[#706f6c]">{user.email}</p>
                <p className="mt-4 text-xs text-[#706f6c]">User #{user.id}</p>
            </main>
        </div>
    );
}
