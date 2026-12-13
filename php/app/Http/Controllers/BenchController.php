<?php

namespace App\Http\Controllers;

use App\Bench\Dataset;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

class BenchController extends Controller
{
    public function info(): JsonResponse
    {
        return response()->json([
            'seeded' => Dataset::seeded(),
            'counts' => Dataset::counts(),
            'snapshot' => Dataset::counts('tpl_'),
        ]);
    }

    /** Builds the snapshot a step at a time; the client calls this until `done` (`?restart=1` starts over). */
    public function seedStep(Request $request): JsonResponse
    {
        return response()->json(Dataset::seedStep($request->boolean('restart')));
    }

    /** The client calls this until `done`; `?restart=1` on the first call starts a fresh reset. */
    public function resetStep(Request $request): JsonResponse
    {
        if (! Dataset::seeded()) {
            return response()->json(['message' => 'The snapshot is not seeded yet: call /bench/seed/step first.'], 409);
        }

        return response()->json(Dataset::resetStep($request->boolean('restart')));
    }
}
