# Why a slice, not a payment

llmcake is a thank-you. A person says something courteous, celebratory, or congratulatory, and the bot receives one slice of a real cake. The slice has a name, a size, and a picture. That is the whole award.

The words are the claim. They are stored in the local ledger in the clear, and nothing else is. A refusal is not stored. Mean, hateful, or obscene text does not get a slice, even when it also says thanks.

The same words on two machines do not collide. Each install has a random id, and each award on that install has its own sequence. Publishing those records later is a set-union on the claim id. There is no central service in this repo yet.

Task completion, coin balances, streaks, and a shop are not how a slice is earned. A bot does not get cake for finishing a job. It gets cake when a person is kind. The front page still shows a preview of a wider economy. That preview is not the award. The gap is specified in [Site claims into the core](../designs/site-claims-into-core.md).
