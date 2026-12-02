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

import type { INodeProperties, IExecuteFunctions, INodeExecutionData } from 'n8n-workflow';
import { organizationLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['document'],
		operation: ['updateApprovalSettings'],
	}),
	{
		displayName: 'Update Fields',
		name: 'updateFields',
		type: 'collection',
		placeholder: 'Add Field',
		default: {},
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['updateApprovalSettings'],
			},
		},
		options: [
			{
				displayName: 'Block Self-Approval',
				name: 'blockSelfApproval',
				type: 'boolean',
				default: false,
				description: 'Whether the member who requests an approval is kept from being one of its approvers and from approving it',
			},
			{
				displayName: 'Minimum Approvers',
				name: 'minimumApprovers',
				type: 'number',
				typeOptions: {
					minValue: 1,
					maxValue: 100,
				},
				default: 1,
				description: 'The fewest approvers an approval request must list, between 1 and 100',
			},
			{
				displayName: 'Require Approval',
				name: 'requireApproval',
				type: 'boolean',
				default: false,
				description: 'Whether every published version needs an approval. While it is on, minor versions cannot be published.',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const updateFields = this.getNodeParameter('updateFields', itemIndex, {}) as {
		blockSelfApproval?: boolean;
		requireApproval?: boolean;
		minimumApprovers?: number;
	};

	const query = `
		mutation UpdateDocumentApprovalSettings($input: UpdateDocumentApprovalSettingsInput!) {
			updateDocumentApprovalSettings(input: $input) {
				documentApprovalSettings {
					blockSelfApproval
					requireApproval
					minimumApprovers
					updatedAt
				}
			}
		}
	`;

	// Only the fields that were added are sent; the others keep their value.
	const input: Record<string, unknown> = { organizationId };
	if (updateFields.blockSelfApproval !== undefined) input.blockSelfApproval = updateFields.blockSelfApproval;
	if (updateFields.requireApproval !== undefined) input.requireApproval = updateFields.requireApproval;
	if (updateFields.minimumApprovers !== undefined) input.minimumApprovers = updateFields.minimumApprovers;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
