import assert from 'node:assert/strict';
import test from 'node:test';
import { loadChannelSchema } from './load-channel-schema.mjs';
import {
  collectPriceFormValidationIssues,
  mapPriceFormDataToSaveInput,
  mapSaveInputsToFormData,
  mapServerPricesToFormData,
  replaceCatalogServiceTierPrices,
} from './model-price-form.ts';

const usageItem = (itemCode, usagePerUnit) => ({
  itemCode,
  pricing: {
    mode: 'usage_per_unit',
    usagePerUnit,
  },
});

const tieredItem = (itemCode, mode, bounds) => ({
  itemCode,
  pricing: {
    mode,
    usageTiered: {
      tiers: [...bounds.map((upTo) => ({ upTo, pricePerUnit: '1' })), { upTo: null, pricePerUnit: '2' }],
    },
  },
});

test('preserves service-tier prices through query, form, and mutation mapping', () => {
  const serverPrices = [
    {
      id: 'price_1',
      modelID: 'gpt-5.3-codex',
      price: {
        items: [
          {
            ...usageItem('prompt_tokens', 1.25),
            promptWriteCacheVariants: [
              {
                variantCode: 'five_min',
                pricing: {
                  mode: 'usage_tiered',
                  usageTiered: {
                    tiers: [
                      { upTo: 1000, pricePerUnit: 0.5 },
                      { upTo: null, pricePerUnit: 0.25 },
                    ],
                  },
                },
              },
            ],
          },
        ],
        serviceTierPrices: [
          {
            serviceTier: ' PRIORITY ',
            items: [
              usageItem('prompt_tokens', 2.5),
              {
                itemCode: 'completion_tokens',
                pricing: {
                  mode: 'flat_fee',
                  flatFee: 3,
                },
              },
            ],
          },
        ],
      },
    },
  ];

  const formData = mapServerPricesToFormData(serverPrices);

  assert.equal(formData.prices[0].price.items[0].pricing.usagePerUnit, '1.25');
  assert.equal(formData.prices[0].price.items[0].promptWriteCacheVariants[0].pricing.usageTiered.tiers[0].pricePerUnit, '0.5');
  assert.equal(formData.prices[0].price.serviceTierPrices[0].items[0].pricing.usagePerUnit, '2.5');
  assert.equal(formData.prices[0].price.serviceTierPrices[0].items[1].pricing.flatFee, '3');

  assert.deepEqual(mapPriceFormDataToSaveInput(formData), [
    {
      modelId: 'gpt-5.3-codex',
      price: {
        items: [
          {
            itemCode: 'prompt_tokens',
            pricing: {
              mode: 'usage_per_unit',
              flatFee: null,
              usagePerUnit: '1.25',
              usageTiered: null,
            },
            promptWriteCacheVariants: [
              {
                variantCode: 'five_min',
                pricing: {
                  mode: 'usage_tiered',
                  flatFee: null,
                  usagePerUnit: null,
                  usageTiered: {
                    tiers: [
                      { upTo: 1000, pricePerUnit: '0.5' },
                      { upTo: null, pricePerUnit: '0.25' },
                    ],
                  },
                },
              },
            ],
          },
        ],
        serviceTierPrices: [
          {
            serviceTier: 'priority',
            items: [
              {
                itemCode: 'prompt_tokens',
                pricing: {
                  mode: 'usage_per_unit',
                  flatFee: null,
                  usagePerUnit: '2.5',
                  usageTiered: null,
                },
                promptWriteCacheVariants: [],
              },
              {
                itemCode: 'completion_tokens',
                pricing: {
                  mode: 'flat_fee',
                  flatFee: '3',
                  usagePerUnit: null,
                  usageTiered: null,
                },
                promptWriteCacheVariants: [],
              },
            ],
          },
        ],
        schedule: null,
      },
    },
  ]);
});

test('preserves service-tier prices imported from upstream JSON', () => {
  const imported = [
    {
      modelId: 'gpt-5.3-codex',
      price: {
        items: [usageItem('prompt_tokens', ' 1 ')],
        serviceTierPrices: [
          {
            serviceTier: ' Ultrafast ',
            items: [usageItem('completion_tokens', ' 8 ')],
          },
        ],
      },
    },
  ];

  const formData = mapSaveInputsToFormData(imported);
  assert.equal(formData.prices[0].price.serviceTierPrices[0].items[0].pricing.usagePerUnit, ' 8 ');
  assert.equal(mapPriceFormDataToSaveInput(formData)[0].price.items[0].pricing.usagePerUnit, '1');
  assert.equal(mapPriceFormDataToSaveInput(formData)[0].price.serviceTierPrices[0].serviceTier, 'ultrafast');
  assert.equal(mapPriceFormDataToSaveInput(formData)[0].price.serviceTierPrices[0].items[0].pricing.usagePerUnit, '8');
});

test('preserves scheduled prompt cache variants through form and mutation mapping', () => {
  // Scheduled items use the same billing shape as base items and must not lose variant prices on save.
  const serverPrices = [
    {
      id: 'price_1',
      modelID: 'gpt-5.3-codex',
      price: {
        items: [usageItem('prompt_tokens', 1)],
        serviceTierPrices: [],
        schedule: {
          timezone: 'UTC',
          overrides: [
            {
              name: 'Night cache price',
              priority: 1,
              when: { weekdays: [1, 2, 3, 4, 5] },
              items: [
                {
                  ...usageItem('prompt_write_cached_tokens', 4),
                  promptWriteCacheVariants: [
                    {
                      variantCode: 'one_hour',
                      pricing: { mode: 'flat_fee', flatFee: 1.5 },
                    },
                  ],
                },
              ],
            },
          ],
        },
      },
    },
  ];

  const formData = mapServerPricesToFormData(serverPrices);
  assert.equal(formData.prices[0].price.schedule.overrides[0].items[0].pricing.usagePerUnit, '4');
  assert.equal(formData.prices[0].price.schedule.overrides[0].items[0].promptWriteCacheVariants[0].pricing.flatFee, '1.5');

  const savedSchedule = mapPriceFormDataToSaveInput(formData)[0].price.schedule;
  assert.deepEqual(savedSchedule, {
    timezone: 'UTC',
    overrides: [
      {
        name: 'Night cache price',
        priority: 1,
        when: {
          dailyTime: null,
          weekdays: [1, 2, 3, 4, 5],
          dateRange: null,
        },
        items: [
          {
            itemCode: 'prompt_write_cached_tokens',
            pricing: {
              mode: 'usage_per_unit',
              flatFee: null,
              usagePerUnit: '4',
              usageTiered: null,
            },
            promptWriteCacheVariants: [
              {
                variantCode: 'one_hour',
                pricing: {
                  mode: 'flat_fee',
                  flatFee: '1.5',
                  usagePerUnit: null,
                  usageTiered: null,
                },
              },
            ],
          },
        ],
      },
    ],
  });
});

test('catalog application replaces stale service-tier prices without replacing manual base prices', () => {
  const currentPrice = {
    items: [usageItem('prompt_tokens', '9')],
    serviceTierPrices: [
      {
        serviceTier: 'stale',
        items: [usageItem('prompt_tokens', '99')],
      },
    ],
  };
  const catalogPrice = {
    items: [usageItem('prompt_tokens', '1')],
    serviceTierPrices: [
      {
        serviceTier: 'priority',
        items: [usageItem('prompt_tokens', '2')],
      },
    ],
  };

  const result = replaceCatalogServiceTierPrices(currentPrice, catalogPrice);

  assert.deepEqual(result.items, currentPrice.items);
  assert.deepEqual(result.serviceTierPrices, catalogPrice.serviceTierPrices);
  assert.notEqual(result.serviceTierPrices, catalogPrice.serviceTierPrices);
  assert.deepEqual(currentPrice.serviceTierPrices[0].serviceTier, 'stale');
});

test('validates service-tier names and nested price items with the same rules as base prices', () => {
  const formData = {
    prices: [
      {
        modelId: 'gpt-5.3-codex',
        price: {
          items: [usageItem('prompt_tokens', '1')],
          serviceTierPrices: [
            {
              serviceTier: ' ',
              items: [usageItem('prompt_tokens', '')],
            },
            {
              serviceTier: 'priority',
              items: [usageItem('prompt_tokens', '2'), usageItem('prompt_tokens', '3')],
            },
            {
              serviceTier: ' Priority ',
              items: [
                {
                  itemCode: 'prompt_write_cached_tokens',
                  pricing: { mode: 'usage_per_unit', usagePerUnit: '4' },
                  promptWriteCacheVariants: [
                    {
                      variantCode: 'five_min',
                      pricing: { mode: 'flat_fee', flatFee: '' },
                    },
                    {
                      variantCode: 'five_min',
                      pricing: { mode: 'flat_fee', flatFee: '1' },
                    },
                  ],
                },
              ],
            },
          ],
        },
      },
    ],
  };

  const issues = collectPriceFormValidationIssues(formData);
  const issueCodes = issues.map((issue) => issue.code);

  assert.ok(issueCodes.includes('serviceTierRequired'));
  assert.equal(issueCodes.filter((code) => code === 'duplicateServiceTier').length, 2);
  assert.ok(issueCodes.includes('priceRequired'));
  assert.equal(issueCodes.filter((code) => code === 'duplicateItemCode').length, 2);
  assert.equal(issueCodes.filter((code) => code === 'duplicateVariantCode').length, 2);
});

test('validates scheduled items with the same duplicate rules as base prices', () => {
  // Schedule overrides become the active billing list, so duplicate items and variants must be rejected before save.
  const formData = {
    prices: [
      {
        modelId: 'gpt-5.3-codex',
        price: {
          items: [usageItem('prompt_tokens', '1')],
          serviceTierPrices: [],
          schedule: {
            timezone: 'UTC',
            overrides: [
              {
                name: 'Duplicate schedule prices',
                priority: 1,
                when: { weekdays: [1] },
                items: [
                  usageItem('prompt_tokens', '2'),
                  {
                    itemCode: 'prompt_tokens',
                    pricing: { mode: 'usage_per_unit', usagePerUnit: '3' },
                    promptWriteCacheVariants: [
                      { variantCode: 'five_min', pricing: { mode: 'flat_fee', flatFee: '1' } },
                      { variantCode: 'five_min', pricing: { mode: 'flat_fee', flatFee: '2' } },
                    ],
                  },
                ],
              },
            ],
          },
        },
      },
    ],
  };

  const issues = collectPriceFormValidationIssues(formData);
  assert.equal(issues.filter((issue) => issue.code === 'duplicateItemCode').length, 2);
  assert.equal(issues.filter((issue) => issue.code === 'duplicateVariantCode').length, 2);
  assert.ok(issues.every((issue) => issue.path.includes('schedule')));
});

test('accepts positive strictly increasing tier bounds for tiered, volume, and context prices', () => {
  const formData = {
    prices: [
      {
        modelId: 'gpt-5.3-codex',
        price: {
          items: [
            tieredItem('prompt_tokens', 'usage_tiered', [100, 200]),
            tieredItem('completion_tokens', 'usage_volume', [100, 200]),
            tieredItem('prompt_cached_tokens', 'usage_context', [272000]),
          ],
          serviceTierPrices: [],
        },
      },
    ],
  };

  assert.deepEqual(collectPriceFormValidationIssues(formData), []);
});

test('rejects non-positive and non-increasing tier bounds in base and service-tier prices', () => {
  const cases = [
    {
      name: 'context duplicate bounds',
      item: tieredItem('completion_tokens', 'usage_context', [272000, 272000]),
      serviceTierPath: false,
      invalidTierIndex: 1,
    },
    {
      name: 'service tier context zero bound',
      item: tieredItem('prompt_tokens', 'usage_context', [0]),
      serviceTierPath: true,
      invalidTierIndex: 0,
    },
    {
      name: 'usage tiered decreasing bounds',
      item: tieredItem('prompt_tokens', 'usage_tiered', [200, 100]),
      serviceTierPath: false,
      invalidTierIndex: 1,
    },
    {
      name: 'usage volume duplicate bounds',
      item: tieredItem('prompt_tokens', 'usage_volume', [100, 100]),
      serviceTierPath: false,
      invalidTierIndex: 1,
    },
    {
      name: 'service tier usage tiered zero bound',
      item: tieredItem('prompt_tokens', 'usage_tiered', [0]),
      serviceTierPath: true,
      invalidTierIndex: 0,
    },
    {
      name: 'service tier usage volume negative bound',
      item: tieredItem('prompt_tokens', 'usage_volume', [-1]),
      serviceTierPath: true,
      invalidTierIndex: 0,
    },
  ];

  cases.forEach(({ name, item, serviceTierPath, invalidTierIndex }) => {
    const formData = {
      prices: [
        {
          modelId: 'gpt-5.3-codex',
          price: {
            items: serviceTierPath ? [usageItem('prompt_tokens', '1')] : [item],
            serviceTierPrices: serviceTierPath
              ? [
                  {
                    serviceTier: 'priority',
                    items: [item],
                  },
                ]
              : [],
          },
        },
      ],
    };
    const itemPath = serviceTierPath ? ['prices', 0, 'price', 'serviceTierPrices', 0, 'items', 0] : ['prices', 0, 'price', 'items', 0];

    assert.deepEqual(
      collectPriceFormValidationIssues(formData),
      [
        {
          code: 'priceRequired',
          path: [...itemPath, 'pricing', 'usageTiered', 'tiers', invalidTierIndex, 'upTo'],
        },
      ],
      name
    );
  });
});

test('round-trips context prices in base, service tiers, schedules, and cache variants through JSON and form edits', async () => {
  // Exercise the actual API/JSON-import parser, including its pricing-mode enum.
  const { channelModelPriceSchema, saveChannelModelPriceInputSchema } = await loadChannelSchema();
  const contextItem = {
    ...tieredItem('prompt_write_cached_tokens', 'usage_context', [272000]),
    promptWriteCacheVariants: [
      {
        variantCode: 'one_hour',
        pricing: tieredItem('prompt_write_cached_tokens', 'usage_context', [272000]).pricing,
      },
    ],
  };
  const serverPrices = [
    {
      id: 'context-price',
      modelID: 'gpt-6-astra',
      price: {
        items: [contextItem],
        serviceTierPrices: [{ serviceTier: 'ultrafast', items: [contextItem] }],
        schedule: {
          timezone: 'Asia/Shanghai',
          overrides: [{ name: 'Night', priority: 1, when: { dailyTime: { start: '00:00', end: '06:00' } }, items: [contextItem] }],
        },
      },
    },
  ];
  const form = mapServerPricesToFormData(serverPrices.map((price) => channelModelPriceSchema.parse(price)));
  const allItems = [
    form.prices[0].price.items[0],
    form.prices[0].price.serviceTierPrices[0].items[0],
    form.prices[0].price.schedule.overrides[0].items[0],
  ];
  for (const item of allItems) {
    assert.equal(item.pricing.mode, 'usage_context');
    item.pricing.usageTiered.tiers[1].pricePerUnit = ' 75 ';
    item.promptWriteCacheVariants[0].pricing.usageTiered.tiers[0].pricePerUnit = ' 12.5 ';
  }
  assert.deepEqual(collectPriceFormValidationIssues(form), []);
  const saved = mapPriceFormDataToSaveInput(form);
  const reimported = mapSaveInputsToFormData(
    JSON.parse(JSON.stringify(saved)).map((price) => saveChannelModelPriceInputSchema.parse(price))
  );
  assert.deepEqual(collectPriceFormValidationIssues(reimported), []);
  assert.deepEqual(mapPriceFormDataToSaveInput(reimported), saved);
  for (const item of [
    saved[0].price.items[0],
    saved[0].price.serviceTierPrices[0].items[0],
    saved[0].price.schedule.overrides[0].items[0],
  ]) {
    assert.equal(item.pricing.mode, 'usage_context');
    assert.deepEqual(item.pricing.usageTiered.tiers, [
      { upTo: 272000, pricePerUnit: '1' },
      { upTo: null, pricePerUnit: '75' },
    ]);
    assert.equal(item.promptWriteCacheVariants[0].pricing.mode, 'usage_context');
    assert.equal(item.promptWriteCacheVariants[0].pricing.usageTiered.tiers[0].pricePerUnit, '12.5');
  }
});

test('round-trips variant-only cache pricing in base, service tiers, and schedules', async () => {
  const { channelModelPriceSchema, saveChannelModelPriceInputSchema } = await loadChannelSchema();
  for (const mode of ['', null, undefined]) {
    const item = {
      itemCode: 'prompt_write_cached_tokens',
      pricing: { mode },
      promptWriteCacheVariants: [
        { variantCode: 'five_min', pricing: { mode: 'usage_per_unit', usagePerUnit: 2.5 } },
        {
          variantCode: 'one_hour',
          pricing: { mode: 'usage_context', usageTiered: { tiers: [{ upTo: null, pricePerUnit: 3.5 }] } },
        },
      ],
    };
    const serverPrice = channelModelPriceSchema.parse({
      id: 'variant-price',
      modelID: 'cache-model',
      price: {
        items: [item],
        serviceTierPrices: [{ serviceTier: 'priority', items: [item] }],
        schedule: {
          timezone: 'UTC',
          overrides: [{ name: 'Night', priority: 1, when: { weekdays: [1] }, items: [item] }],
        },
      },
    });
    const form = mapServerPricesToFormData([serverPrice]);
    assert.deepEqual(collectPriceFormValidationIssues(form), []);
    for (const priceItem of [
      form.prices[0].price.items[0],
      form.prices[0].price.serviceTierPrices[0].items[0],
      form.prices[0].price.schedule.overrides[0].items[0],
    ]) {
      assert.equal(priceItem.pricing.mode, '');
      assert.equal(priceItem.promptWriteCacheVariants[0].pricing.usagePerUnit, '2.5');
      assert.equal(priceItem.promptWriteCacheVariants[1].pricing.mode, 'usage_context');
    }
    const saved = mapPriceFormDataToSaveInput(form);
    for (const priceItem of [
      saved[0].price.items[0],
      saved[0].price.serviceTierPrices[0].items[0],
      saved[0].price.schedule.overrides[0].items[0],
    ]) {
      assert.equal(priceItem.pricing.mode, null);
    }
    const reimported = mapSaveInputsToFormData(
      JSON.parse(JSON.stringify(saved)).map((price) => saveChannelModelPriceInputSchema.parse(price))
    );
    assert.deepEqual(collectPriceFormValidationIssues(reimported), []);
    assert.deepEqual(mapPriceFormDataToSaveInput(reimported), saved);
  }
});

test('rejects missing modes on ordinary items, cache writes without variants, and variants', () => {
  for (const mode of ['', null, undefined]) {
    const form = {
      prices: [
        {
          modelId: 'cache-model',
          price: {
            items: [
              {
                itemCode: 'prompt_tokens',
                pricing: { mode },
                promptWriteCacheVariants: [{ variantCode: 'five_min', pricing: { mode: 'usage_per_unit', usagePerUnit: '1' } }],
              },
              { itemCode: 'prompt_write_cached_tokens', pricing: { mode }, promptWriteCacheVariants: [] },
            ],
            serviceTierPrices: [
              {
                serviceTier: 'priority',
                items: [
                  {
                    itemCode: 'prompt_write_cached_tokens',
                    pricing: { mode },
                    promptWriteCacheVariants: [{ variantCode: 'five_min', pricing: { mode } }],
                  },
                ],
              },
            ],
          },
        },
      ],
    };
    assert.deepEqual(collectPriceFormValidationIssues(form), [
      { code: 'priceRequired', path: ['prices', 0, 'price', 'items', 0, 'pricing', 'mode'] },
      { code: 'priceRequired', path: ['prices', 0, 'price', 'items', 1, 'pricing', 'mode'] },
      {
        code: 'priceRequired',
        path: ['prices', 0, 'price', 'serviceTierPrices', 0, 'items', 0, 'promptWriteCacheVariants', 0, 'pricing', 'mode'],
      },
    ]);
  }
});

test('validates context tiers inside scheduled cache variants and service-tier overrides', () => {
  const form = {
    prices: [
      {
        modelId: 'gpt-6-astra',
        price: {
          items: [tieredItem('completion_tokens', 'usage_context', [272000])],
          serviceTierPrices: [
            {
              serviceTier: 'ultrafast',
              items: [
                {
                  itemCode: 'completion_tokens',
                  pricing: { mode: 'usage_context', usageTiered: { tiers: [] } },
                },
              ],
            },
          ],
          schedule: {
            timezone: 'UTC',
            overrides: [
              {
                name: 'Invalid cache threshold',
                priority: 1,
                when: {},
                items: [
                  {
                    ...usageItem('prompt_write_cached_tokens', '1'),
                    promptWriteCacheVariants: [
                      {
                        variantCode: 'one_hour',
                        pricing: { mode: 'usage_context', usageTiered: { tiers: [{ upTo: 272000, pricePerUnit: '' }] } },
                      },
                    ],
                  },
                ],
              },
            ],
          },
        },
      },
    ],
  };
  const issues = collectPriceFormValidationIssues(form);
  assert.equal(issues.length, 3);
  assert.deepEqual(issues[0].path, ['prices', 0, 'price', 'serviceTierPrices', 0, 'items', 0, 'pricing', 'usageTiered']);
  assert.ok(issues.slice(1).every((issue) => issue.path.includes('schedule') && issue.path.includes('promptWriteCacheVariants')));
  assert.deepEqual(
    issues.slice(1).map((issue) => issue.path.at(-1)),
    ['pricePerUnit', 'upTo']
  );
});

test('round-trips Realtime modality codes alongside service tiers and scheduled prices', async () => {
  const { channelModelPriceSchema, saveChannelModelPriceInputSchema, priceItemCodeSchema } = await loadChannelSchema();
  const realtimeCodes = priceItemCodeSchema.options.filter((code) => code.startsWith('realtime_'));
  assert.equal(realtimeCodes.length, 9);
  const items = realtimeCodes.map((code) => usageItem(code, '1.25'));
  const source = channelModelPriceSchema.parse({
    id: 'realtime-price',
    modelID: 'gpt-realtime',
    price: {
      items,
      serviceTierPrices: [{ serviceTier: 'priority', items }],
      schedule: {
        timezone: 'UTC',
        overrides: [{ name: 'Night', priority: 1, when: { dailyTime: { start: '00:00', end: '06:00' } }, items }],
      },
    },
  });
  const form = mapServerPricesToFormData([source]);
  assert.deepEqual(collectPriceFormValidationIssues(form), []);
  const [saved] = mapPriceFormDataToSaveInput(form);
  const parsed = saveChannelModelPriceInputSchema.parse(JSON.parse(JSON.stringify(saved)));
  for (const mappedItems of [parsed.price.items, parsed.price.serviceTierPrices[0].items, parsed.price.schedule.overrides[0].items]) {
    assert.deepEqual(mappedItems.map((item) => item.itemCode), realtimeCodes);
    assert.ok(mappedItems.every((item) => item.pricing.usagePerUnit === '1.25'));
  }
});
