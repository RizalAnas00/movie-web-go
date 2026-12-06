import { Link } from '@inertiajs/react';

interface MovieGenre {
    id: number;
    name: string;
}

interface Movie {
    id: number;
    title: string;
    overview: string | null;
    genres: MovieGenre[];
}

interface Props {
    movies: {
        data: Movie[];
        prev_page_url: string | null;
        next_page_url: string | null;
    };
}

export default function Index({ movies }: Props) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-white px-6 text-[#1b1b18]">
            <main className="w-full max-w-sm rounded-lg border border-[#1b1b18]/10 p-6">
                <h1 className="text-lg font-medium">Movies</h1>
                <ul className="mt-4 space-y-2">
                    {movies.data.map((m) => (
                        <li key={m.id} className="border-b border-[#1b1b18]/10 pb-2">
                            <h2 className="text-md font-medium">{m.title}</h2>
                            <p className="text-sm text-[#706f6c]">{m.overview}</p>
                            {m.genres.length > 0 && (
                                <ul className="mt-2 flex flex-wrap gap-2">
                                    {m.genres.map((genre) => (
                                        <li key={genre.id} className="bg-[#1b1b18]/10 px-2 py-1 text-sm">
                                            {genre.name}
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </li>
                    ))}
                </ul>
                <nav className="mt-4 flex justify-between text-sm">
                    {movies.prev_page_url ? <Link href={movies.prev_page_url}>Previous</Link> : <span />}
                    {movies.next_page_url && <Link href={movies.next_page_url}>Next</Link>}
                </nav>
            </main>
        </div>
    );
}
