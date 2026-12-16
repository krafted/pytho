<?php

namespace App\Actions\Socialstream;

use App\Models\User;
use Illuminate\Support\Facades\DB;
use JoelButcher\Socialstream\Contracts\CreatesConnectedAccounts;
use JoelButcher\Socialstream\Contracts\CreatesUserFromProvider;
use JoelButcher\Socialstream\Socialstream;
use Laravel\Socialite\Contracts\User as ProviderUser;

class CreateUserFromProvider implements CreatesUserFromProvider
{
    /**
     * Create a new action instance.
     */
    public function __construct(public CreatesConnectedAccounts $createsConnectedAccounts)
    {
    }

    /**
     * Create a new user from a social provider user.
     */
    public function create(string $provider, ProviderUser $providerUser): User
    {
        $nickname = $providerUser->getNickname();
        $usernameTaken = $nickname && User::where('username', $nickname)->exists();

        return DB::transaction(function () use ($provider, $providerUser, $nickname, $usernameTaken) {
            return tap(User::create([
                'name' => $providerUser->getName() ?? $nickname,
                'username' => ($nickname && ! $usernameTaken) ? $nickname : User::generateUsername(),
                'email' => $providerUser->getEmail(),
            ]), function (User $user) use ($provider, $providerUser) {
                $user->markEmailAsVerified();

                if (Socialstream::hasProviderAvatarsFeature() && $providerUser->getAvatar()) {
                    $user->forceFill(['profile_photo_path' => $providerUser->getAvatar()])->save();
                }

                $this->createsConnectedAccounts->create($user, $provider, $providerUser);
            });
        });
    }
}
