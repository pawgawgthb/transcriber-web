import { Link, router } from '@inertiajs/react';

type Props = {
    user: {
        id: number;
        name: string;
        email: string;
    };
};

export default function Dashboard({ user }: Props) {
    return (
        <main className="min-h-screen bg-gray-950 p-10 text-white">
            <header className="flex items-center justify-between">
                <h1 className="text-3xl font-bold">
                    Transcriber
                </h1>

                <button
                    onClick={() => router.post('/logout')}
                    className="rounded-lg bg-gray-800 px-4 py-2"
                >
                    Sign out
                </button>
            </header>
	    <Link href="/categories" className="inline-block rounded-lg bg-blue-600 px-4 py-2">
    		Manage categories
	    </Link>
            <section className="mt-10">
                <h2 className="text-2xl">
                    Welcome, {user.name}
                </h2>

                <p className="text-gray-400">
                    {user.email}
                </p>
            </section>
        </main>
    );
}
