<?php

namespace App\Http\Controllers;

use App\Models\Pen;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Collection;

class SearchController extends Controller
{
    /**
     * The number of results returned per group.
     */
    protected const LIMIT = 3;

    /**
     * Get the Pen and User search results.
     *
     * Uses whichever Scout engine is configured. The default "database"
     * engine runs plain LIKE queries, so no external search server is needed.
     */
    public function index(Request $request): array
    {
        $query = trim((string) $request->query('search', ''));

        $results = [
            'allPens' => $this->getAllPens($request, $query),
            'users' => $this->getUsers($query),
        ];

        if ($request->user()) {
            $results['ownedPens'] = $this->getOwnedPens($request, $query);
        }

        return $results;
    }

    protected function getAllPens(Request $request, string $query): Collection
    {
        $search = Pen::search($query)->where('visibility', 'public');

        if ($request->user()) {
            $search->whereNotIn('user_id', [$request->user()->id]);
        }

        return $search->take(self::LIMIT)->get()
            ->map(fn (Pen $pen) => $this->formatPen($pen, $query))
            ->values();
    }

    protected function getOwnedPens(Request $request, string $query): Collection
    {
        return Pen::search($query)
            ->where('user_id', $request->user()->id)
            ->take(self::LIMIT)
            ->get()
            ->map(fn (Pen $pen) => $this->formatPen($pen, $query))
            ->values();
    }

    protected function getUsers(string $query): Collection
    {
        return User::search($query)
            ->take(self::LIMIT)
            ->get()
            ->map(fn (User $user) => [
                'slug' => $user->username,
                'name' => $this->highlight($user->name, $query),
                'username' => $this->highlight($user->username, $query),
            ])
            ->values();
    }

    protected function formatPen(Pen $pen, string $query): array
    {
        return [
            'slug' => $pen->slug,
            'title' => $this->highlight($pen->title, $query),
            'description' => $this->highlight($pen->description, $query),
        ];
    }

    /**
     * Escape a value and wrap matches of the query in <em> tags, matching
     * the markup the front end previously received from Meilisearch.
     */
    protected function highlight(?string $value, string $query): string
    {
        $escaped = e((string) $value);

        if ($query === '') {
            return $escaped;
        }

        $pattern = '/' . preg_quote(e($query), '/') . '/iu';

        return preg_replace($pattern, '<em>$0</em>', $escaped) ?? $escaped;
    }
}
