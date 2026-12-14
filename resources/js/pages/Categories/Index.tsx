import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

type Category = {
    id: number;
    name: string;
};

type Props = {
    categories: Category[];
};

export default function Index({ categories }: Props) {
    const form = useForm({
        name: '',
    });

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        form.post('/categories', {
            onSuccess: () => form.reset(),
        });
    }

    return (
        <main className="min-h-screen bg-gray-950 p-10 text-white">
            <Head title="Categories" />

            <header className="mb-10 flex items-center justify-between">
                <h1 className="text-3xl font-bold">Categories</h1>

                <Link
                    href="/dashboard"
                    className="rounded-lg bg-gray-800 px-4 py-2"
                >
                    Dashboard
                </Link>
            </header>

            <section className="mb-10 rounded-xl bg-gray-900 p-6">
                <h2 className="mb-4 text-xl font-semibold">
                    Add category
                </h2>

                <form onSubmit={submit}>
                    <div className="flex gap-4">
                        <input
                            type="text"
                            value={form.data.name}
                            onChange={(event) =>
                                form.setData('name', event.target.value)
                            }
                            placeholder="Category name"
                            maxLength={100}
                            className="flex-1 rounded-lg border border-gray-700 bg-gray-800 px-4 py-2"
                        />

                        <button
                            type="submit"
                            disabled={form.processing}
                            className="rounded-lg bg-blue-600 px-6 py-2 hover:bg-blue-500 disabled:opacity-50"
                        >
                            {form.processing ? 'Saving...' : 'Add category'}
                        </button>
                    </div>

                    {form.errors.name && (
                        <p className="mt-2 text-sm text-red-400">
                            {form.errors.name}
                        </p>
                    )}
                </form>
            </section>

            <section>
                <h2 className="mb-4 text-xl font-semibold">
                    My categories
                </h2>

                {!categories?.length ? (
                    <p className="text-gray-400">
                        You have no categories yet.
                    </p>
                ) : (
                    <div className="grid gap-4 md:grid-cols-3">
                        {categories.map((category) => (
                            <div
                                key={category.id}
                                className="rounded-xl bg-gray-900 p-6"
                            >
                                <h3 className="font-semibold">
                                    {category.name}
                                </h3>
                            </div>
                        ))}
                    </div>
                )}
            </section>
        </main>
    );
}
