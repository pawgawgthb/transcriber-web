export default function Login() {
    return (
        <main className="flex min-h-screen items-center justify-center bg-gray-950">
            <div className="w-full max-w-md rounded-xl bg-gray-900 p-10 text-center shadow-xl">
                <h1 className="mb-2 text-3xl font-bold text-white">
                    Transcriber
                </h1>

                <p className="mb-8 text-gray-400">
                    Your personal video transcription library
                </p>

                <a
                    href="/auth/google/redirect"
                    className="block rounded-lg bg-white px-6 py-3 font-semibold text-gray-900 hover:bg-gray-200"
                >
                    Sign in with Google
                </a>
            </div>
        </main>
    );
}
