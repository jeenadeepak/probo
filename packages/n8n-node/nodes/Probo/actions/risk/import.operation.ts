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
import { NodeOperationError } from 'n8n-workflow';
import { organizationLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['risk'],
		operation: ['import'],
	}),
	{
		displayName: 'Risks',
		name: 'risks',
		type: 'json',
		displayOptions: {
			show: {
				resource: ['risk'],
				operation: ['import'],
			},
		},
		default: '[]',
		description:
			'JSON array of up to 1000 risks, each with name, category and optionally description and note. Every risk is checked first: when one is invalid, none is created and the errors are returned with their position, from 1.',
		required: true,
	},
	{
		displayName: 'Dry Run',
		name: 'dryRun',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['risk'],
				operation: ['import'],
			},
		},
		default: false,
		description: 'Whether to check the risks without creating them',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const value = this.getNodeParameter('risks', itemIndex) as unknown;
	const dryRun = this.getNodeParameter('dryRun', itemIndex, false) as boolean;

	let risks = value;
	if (typeof value === 'string') {
		try {
			risks = JSON.parse(value);
		} catch {
			throw new NodeOperationError(this.getNode(), 'Risks must be a JSON array', { itemIndex });
		}
	}

	if (!Array.isArray(risks)) {
		throw new NodeOperationError(this.getNode(), 'Risks must be a JSON array', { itemIndex });
	}

	const query = `
		mutation ImportRisks($input: ImportRisksInput!) {
			importRisks(input: $input) {
				riskEdges {
					node {
						id
						referenceId
						name
						description
						category
						note
						createdAt
						updatedAt
					}
				}
				errors {
					row
					field
					code
					message
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: { organizationId, risks, dryRun },
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
