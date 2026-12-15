class Solution {
public:
    vector<vector<int>> findFarmland(vector<vector<int>>& land) {
        int n=land.size(),m=land[0].size();
        vector<vector<int>> ans;
        for(int i=0;i<n;i++){
            for(int j=0;j<m;j++){
                if(land[i][j]==1){
                    int row=i+1,col=j+1;
                    while(row<n && land[row][j]==1){row++;}
                    while(col<m && land[i][col]==1){col++;}
                    ans.push_back({i,j,row-1,col-1});
                    for(int l=i;l<=row-1;l++){
                        for(int r=j;r<=col-1;r++){
                            land[l][r]=0;
                        }
                    }
                }
            }
        }
        return ans;
    }
};
