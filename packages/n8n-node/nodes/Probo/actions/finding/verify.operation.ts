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
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	{
		displayName: 'Finding ID',
		name: 'findingId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['finding'],
				operation: ['verify'],
			},
		},
		default: '',
		description: 'The ID of the finding to verify. The owner of the finding cannot verify it.',
		required: true,
	},
	{
		displayName: 'Result',
		name: 'result',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['finding'],
				operation: ['verify'],
			},
		},
		options: [
			{
				name: 'Effective',
				value: 'EFFECTIVE',
				description: 'The corrective action works. The finding is closed.',
			},
			{
				name: 'Not Effective',
				value: 'NOT_EFFECTIVE',
				description: 'The corrective action does not work. The finding moves back to in progress.',
			},
		],
		default: 'EFFECTIVE',
		description: 'Whether the corrective action of the finding is effective',
		required: true,
	},
	{
		displayName: 'Notes',
		name: 'notes',
		type: 'string',
		typeOptions: {
			rows: 4,
		},
		displayOptions: {
			show: {
				resource: ['finding'],
				operation: ['verify'],
			},
		},
		default: '',
		description: 'What was checked and what was found',
		required: true,
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const findingId = this.getNodeParameter('findingId', itemIndex) as string;
	const result = this.getNodeParameter('result', itemIndex) as string;
	const notes = this.getNodeParameter('notes', itemIndex) as string;

	const query = `
		mutation VerifyFinding($input: VerifyFindingInput!) {
			verifyFinding(input: $input) {
				finding {
					id
					status
					verifications {
						verifier {
							id
							fullName
						}
						result
						notes
						verifiedAt
					}
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: { findingId, result, notes },
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
