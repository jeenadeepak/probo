// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

import type { IDataObject, IExecuteFunctions, INodeExecutionData, INodeProperties } from 'n8n-workflow';
import { organizationLocator, personLocator } from '../../locators';
import { proboApiRequest, executionItems } from '../../GenericFunctions';
import { stringArray } from '../../output';

const UPCOMING_ITEM_TYPE_OPTIONS = [
	{ name: 'AI System Review', value: 'AI_SYSTEM_REVIEW' },
	{ name: 'Control Test Due', value: 'CONTROL_TEST_DUE' },
	{ name: 'Document Approval', value: 'DOCUMENT_APPROVAL' },
	{ name: 'Document Signature', value: 'DOCUMENT_SIGNATURE' },
	{ name: 'Evidence Due', value: 'EVIDENCE_DUE' },
	{ name: 'Finding Due', value: 'FINDING_DUE' },
	{ name: 'Obligation Due', value: 'OBLIGATION_DUE' },
	{ name: 'Processing Activity Review', value: 'PROCESSING_ACTIVITY_REVIEW' },
	{ name: 'Task Deadline', value: 'TASK_DEADLINE' },
];

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['upcomingItem'],
		operation: ['getAll'],
	}),
	{
		displayName: 'Filters',
		name: 'filters',
		type: 'collection',
		placeholder: 'Add Filter',
		default: {},
		displayOptions: {
			show: {
				resource: ['upcomingItem'],
				operation: ['getAll'],
			},
		},
		options: [
			personLocator({
				displayName: 'Assignee',
				name: 'assigneeId',
				required: false,
				description:
					'The member whose items to list. Defaults to the caller. Listing another member needs the core:upcoming-item:list-any permission.',
			}),
			{
				displayName: 'From',
				name: 'from',
				type: 'dateTime',
				default: '',
				description: 'Start of the window. Leave empty to keep every overdue item.',
			},
			{
				displayName: 'To',
				name: 'to',
				type: 'dateTime',
				default: '',
				description:
					'Exclusive end of the window. Leave empty to end it 90 days after From, or after now.',
			},
			{
				displayName: 'Types',
				name: 'types',
				type: 'multiOptions',
				options: UPCOMING_ITEM_TYPE_OPTIONS,
				default: [],
				description: 'Kinds of items to list. Leave empty for every kind.',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData[]> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const filters = this.getNodeParameter('filters', itemIndex, {}) as IDataObject;

	const query = `
		query GetUpcomingItems($organizationId: ID!, $filter: UpcomingItemFilter) {
			node(id: $organizationId) {
				... on Organization {
					upcomingItems(filter: $filter) {
						capped
						items {
							type
							date
							title
							status
							record {
								__typename
								id
							}
						}
					}
				}
			}
		}
	`;

	const filter: IDataObject = {};

	const assigneeId = this.getNodeParameter('filters.assigneeId', itemIndex, '', {
		extractValue: true,
	}) as string;
	if (assigneeId) {
		filter.assigneeId = assigneeId;
	}

	const types = stringArray(filters.types);
	if (types.length) {
		filter.types = types;
	}

	if (typeof filters.from === 'string' && filters.from) {
		filter.from = new Date(filters.from).toISOString();
	}

	if (typeof filters.to === 'string' && filters.to) {
		filter.to = new Date(filters.to).toISOString();
	}

	const variables: IDataObject = { organizationId };
	if (Object.keys(filter).length > 0) {
		variables.filter = filter;
	}

	const responseData = await proboApiRequest.call(this, query, variables);
	const data = responseData.data as IDataObject | undefined;
	const node = data?.node as IDataObject | undefined;
	const upcomingItems = node?.upcomingItems as IDataObject | undefined;
	const items = Array.isArray(upcomingItems?.items) ? (upcomingItems.items as IDataObject[]) : [];

	return executionItems(items, itemIndex);
}
