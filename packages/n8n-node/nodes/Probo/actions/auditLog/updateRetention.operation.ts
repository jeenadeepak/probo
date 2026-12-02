// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import type { IExecuteFunctions, INodeExecutionData, INodeProperties } from 'n8n-workflow';
import { organizationLocator } from '../../locators';
import { proboConnectApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['auditLog'],
		operation: ['updateRetention'],
	}),
	{
		displayName: 'Retention',
		name: 'retentionMode',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['auditLog'],
				operation: ['updateRetention'],
			},
		},
		options: [
			{
				name: 'Delete After a Period',
				value: 'DELETE_AFTER',
			},
			{
				name: 'Keep All Entries',
				value: 'KEEP_ALL',
			},
			{
				name: 'Server Setting',
				value: 'SERVER_DEFAULT',
			},
		],
		default: 'SERVER_DEFAULT',
		description: 'How long the organization keeps its audit log entries. Entries older than the new period are deleted at the next run and cannot be recovered.',
		required: true,
	},
	{
		displayName: 'Retention Days',
		name: 'retentionDays',
		type: 'number',
		displayOptions: {
			show: {
				resource: ['auditLog'],
				operation: ['updateRetention'],
				retentionMode: ['DELETE_AFTER'],
			},
		},
		typeOptions: {
			minValue: 30,
			maxValue: 3650,
		},
		default: 365,
		description: 'Delete entries older than this many days',
		required: true,
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const mode = this.getNodeParameter('retentionMode', itemIndex) as string;
	const retentionDays = mode === 'DELETE_AFTER'
		? this.getNodeParameter('retentionDays', itemIndex) as number
		: null;

	const query = `
		mutation UpdateAuditLogRetention($input: UpdateAuditLogRetentionInput!) {
			updateAuditLogRetention(input: $input) {
				auditLogRetention {
					mode
					retentionDays
					effectiveRetentionDays
					cutoff
					expiredEntryCount
					updatedAt
				}
			}
		}
	`;

	const responseData = await proboConnectApiRequest.call(this, query, {
		input: {
			organizationId,
			mode,
			retentionDays,
		},
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
